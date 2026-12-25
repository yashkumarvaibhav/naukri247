package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.sql.Connection;
import java.time.*;
import java.util.*;
import java.util.concurrent.Executors;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.jdbc.core.JdbcTemplate;

// Copied into the test tree only by the manual workflow, on a fresh CI service.
class RoomBenchmark extends JobsIntegrationSupport {
  @Autowired MatchingJobs matching;
  @Autowired MatchingJobsRead read;
  @Autowired JobVectors vectors;
  @Autowired Meaning meaning;
  @Autowired Accounts accounts;
  @Autowired Profiles profiles;
  @Autowired ProfileCatalog catalog;
  @Autowired JdbcTemplate db;

  private static final String BROAD = """
      {"experienceMin":null,"experienceMax":null,"locations":[],"roles":[],"jobTypes":[],
       "workModes":[],"remoteIndia":false,"showMore":true}
      """;

  @Test
  void compare() throws Exception {
    String url = System.getenv("NAUKRI247_DATABASE_URL");
    assertEquals("jdbc:postgresql://127.0.0.1:5432/naukri247_test", url);
    try (var c = JobSeed.crawler(url); var s = c.createStatement()) {
      JobSeed.seed(c);
      s.execute("DELETE FROM jobs.jobs WHERE id <> 9001");
      long user = db.queryForObject("""
          INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,
            profile_prompt_ack_at) VALUES ('room@example.test',now(),'roomseeker','Test User',now(),now(),now())
          RETURNING id
          """, Long.class);
      ConsentFixture.accepted(accounts, user);
      var token = accounts.transaction(() -> accounts.issueSession(user)).token();
      profiles.save(token, Profiles.JSON.readTree("""
          {"version":0,"profile":{
            "basics":{"name":"Test User","headline":"Synthetic Engineer","city":"Pune"},
            "education":[{"institute":"Private School","degree":"Bachelor's","branch":"Computer Science","grade":"8.2"}],
            "availability":{"graduation":"2026-06-01"},
            "skills":[{"name":"Go"},{"name":"Java"},{"name":"React"},{"name":"Kubernetes"},{"name":"PostgreSQL"}],
            "preferences":{"roles":["backend"],"jobTypes":["full_time"],"workModes":["hybrid"],
            "locations":["Pune"],"remoteIndia":true},"experienceOverride":2}}
          """));
      int first = 2;
      for (int count : new int[]{10_000,100_000}) {
        s.execute("""
            INSERT INTO jobs.jobs(id,company_id,title,locations,country_codes,work_mode,job_type,
              posted_at,first_seen_at,description_hash,content_hash,domains,subdomains,seniority,
              experience_min,experience_max,details)
            OVERRIDING SYSTEM VALUE
            SELECT 100000+g,company_id,'Synthetic engineer '||g,
              CASE WHEN g%%99=0 THEN ARRAY['Pune'] ELSE ARRAY['Mumbai'] END,
              country_codes,mode,job_type,now()-g%%180 * interval '1 day',
              first_seen_at,description_hash,content_hash,
              CASE WHEN g%%101=0 THEN ARRAY['hardware_electronics'] ELSE domains END,
              '{backend}','senior',(g%%50)::smallint,(g%%50+4)::smallint,
              '{"skills_required":{"value":["golang","Java","React"]},"skills_preferred":{"value":["Docker","Python"]},"seniority":{"value":"senior","confidence":"high"}}'::jsonb ||
              jsonb_build_object('work_mode',jsonb_build_object('value',mode,'source','api','confidence','high'))
            FROM jobs.jobs CROSS JOIN generate_series(%d,%d) g
            CROSS JOIN LATERAL (SELECT CASE WHEN g%%100=0 THEN 'remote' ELSE 'hybrid' END AS mode) m
            WHERE id=9001
            """.formatted(first,count));
        JobSeed.confirmFixtures(c,100000+first,100000+count);
        first = count+1;
        JobSeed.analyzePublishedJobs(c);
        s.execute("ANALYZE jobs.ready_matching");
        db.execute("ANALYZE app.job_actions");
        assertEquals(count, db.queryForObject("SELECT count(*) FROM jobs.published_ready_matching_jobs",Integer.class));
        plans(user, count);
        var filters = Profiles.JSON.readTree(BROAD);
        Object expected = null;
        for (int round=0; round<4; round++) {
          for (String mode : (round%2==0 ? List.of("off","on") : List.of("on","off"))) {
            clock.advance(Duration.ofSeconds(61));
            read.configureReady(mode);
            long start = System.nanoTime();
            var page = matching.search(user,filters,null);
            long ms = (System.nanoTime()-start)/1_000_000;
            assertEquals(count,page.snapshotCount());
            assertFalse(page.narrowed());
            assertNotNull(page.next());
            if (expected == null) expected = page.jobs();
            assertEquals(expected,page.jobs());
            System.out.printf("ROOM page jobs=%d ready=%s round=%d ms=%d heapAfterGC=%.2f MB%n",
                count,mode,round,ms,JobVectorsTest.used()/1e6);
          }
        }
        memory(c,count);
      }
      for (String index : List.of("posted ON jobs.ready_matching(posted_at)",
          "mode ON jobs.ready_matching(published_work_mode)",
          "domain ON jobs.ready_matching USING gin(domains)",
          "city ON jobs.ready_matching USING gin(locations)",
          "experience ON jobs.ready_matching((coalesce(experience_min,0)))")) {
        s.execute("CREATE INDEX IF NOT EXISTS ready_matching_" + index);
      }
      s.execute("ANALYZE jobs.ready_matching");
      for (String narrow : List.of("\"postedWithinDays\":1","\"workModes\":[\"remote\"]",
          "\"field\":\"hardware_electronics\"","\"locations\":[\"Pune\"],\"hideUnknownLocation\":true",
          "\"experienceMax\":0")) {
        var input = Profiles.JSON.readTree("{"+narrow+"}");
        var query = MatchingFilters.parse(input,Profiles.JSON.createObjectNode(),2,LocalDate.now(),catalog);
        var where = read.filters(user,query.search(),Matching.ProfileSignals.empty());
        String predicate = where.sql.toString();
        if (input.has("experienceMax")) predicate += " AND coalesce(experience_min,0)<=0";
        explain("filter "+narrow,"published_ready_matching_jobs",predicate,where.args.toArray());
      }
    }
  }

  private void plans(long user,int count) {
    for (String table : List.of("published_matching_jobs","published_ready_matching_jobs"))
      explain(count+" "+table,table," WHERE "+Tracker.visibleJob("id"),new Object[]{user});
  }

  private void explain(String label,String table,String predicate,Object[] args) {
    var plan = db.queryForList("""
        EXPLAIN (ANALYZE,BUFFERS,TIMING OFF)
        SELECT id,locations,experience_min,experience_max,fresher_tier,subdomains,seniority,
          seniority_confidence,published_work_mode,remote_scope,skills_required,skills_preferred,
          suggested_min,suggested_max,suggested_label,suggested_cohort,suggested_method,
          suggested_evidence_date,suggested_employers,suggested_posts FROM jobs.
        """.stripTrailing()+table+predicate+" ORDER BY listed_at DESC,id DESC LIMIT 100001",
        String.class,args);
    for (String line : plan)
      if (line.contains("Execution Time") || line.contains("ready_matching") || line.contains("Sort Method"))
        System.out.println("ROOM "+label+" "+line.trim());
  }

  private void memory(Connection c, int count) throws Exception {
    long baseline = JobVectorsTest.used();
    try (var s = c.createStatement()) {
      s.execute("""
          INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector)
          SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),
                 decode(repeat(md5(id::text),24),'hex') FROM jobs.jobs ON CONFLICT DO NOTHING
          """);
      s.execute("""
          INSERT INTO jobs.job_vector_state(model,recipe,finished_at,published_jobs,jobs_with_vector)
          SELECT 'BAAI/bge-small-en-v1.5','r1',now(),count(*),count(*) FROM jobs.jobs
          ON CONFLICT(singleton) DO UPDATE SET finished_at=now(),
          published_jobs=excluded.published_jobs,jobs_with_vector=excluded.jobs_with_vector
          """);
      s.execute("ANALYZE jobs.job_vectors");
    }
    meaning.use(MeaningTest.RULE);
    vectors.refresh(Duration.ZERO);
    assertEquals(count,vectors.size());
    long held = JobVectorsTest.used();
    var lists = new MatchingJobs.Snapshots();
    var now = Instant.now();
    int full = Math.min(MatchingJobs.MAX_SNAPSHOTS, MatchingJobs.Snapshots.MAX_ENTRIES/count);
    for (int i=0;i<full;i++) lists.put("key"+i,new MatchingJobs.Snapshot(i,1,"synthetic",
        LocalDate.now(),new MatchingJobsRead.Watermark(OffsetDateTime.now(),1),now,
        new long[count],null,null,new byte[count*3],new long[count],false,false),now);
    long steady = JobVectorsTest.used();
    try (var threads=Executors.newVirtualThreadPerTaskExecutor();
        var gate=SqlGate.beforeCommit("published_job_vectors WHERE model")) {
      var reload=threads.submit(()->vectors.refresh(Duration.ZERO));
      gate.await(reload);
      long overlap = JobVectorsTest.used();
      java.lang.ref.Reference.reachabilityFence(lists);
      gate.open();
      reload.get();
      System.out.printf("ROOM memory jobs=%d base=%.2f vectorsDelta=%.2f lists=%d listsDelta=%.2f steady=%.2f overlap=%.2f MB%n",
          count,baseline/1e6,(held-baseline)/1e6,full,(steady-held)/1e6,steady/1e6,overlap/1e6);
      assertTrue(overlap < 300_000_000);
    }
    meaning.use(null);
    vectors.refresh();
  }
}
