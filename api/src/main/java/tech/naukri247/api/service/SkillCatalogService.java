package tech.naukri247.api.service;

import org.springframework.stereotype.Service;

import java.util.*;
import java.util.regex.Pattern;
import java.util.stream.Collectors;

@Service
public class SkillCatalogService {

    public record CatalogSkill(String name, String category, List<String> aliases) {}

    private final List<CatalogSkill> catalog;
    private final Map<String, CatalogSkill> byNormalizedName;
    private final List<CompiledMatcher> matchers;

    private record CompiledMatcher(CatalogSkill skill, List<Pattern> patterns) {}

    public SkillCatalogService() {
        this.catalog = initCatalog();
        this.byNormalizedName = new HashMap<>();

        List<CompiledMatcher> matcherList = new ArrayList<>();
        for (CatalogSkill s : catalog) {
            byNormalizedName.put(s.name().toLowerCase(), s);
            List<Pattern> patterns = new ArrayList<>();
            for (String alias : s.aliases()) {
                byNormalizedName.put(alias.toLowerCase(), s);
                // Word boundary matching
                String escaped = Pattern.quote(alias);
                // For special short names like C, C++, C#, R, Go
                if (alias.equalsIgnoreCase("c")) {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9+#])c(?=[^a-zA-Z0-9+#]|$)"));
                } else if (alias.equalsIgnoreCase("r")) {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9+#])r(?=[^a-zA-Z0-9+#]|$)"));
                } else if (alias.equalsIgnoreCase("go")) {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9])(?:go|golang)(?=[^a-zA-Z0-9]|$)"));
                } else if (alias.equalsIgnoreCase("c++")) {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9])(?:c\\+\\+|cpp)(?=[^a-zA-Z0-9]|$)"));
                } else if (alias.equalsIgnoreCase("c#")) {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9])(?:c#|csharp)(?=[^a-zA-Z0-9]|$)"));
                } else {
                    patterns.add(Pattern.compile("(?i)(?<=^|[^a-zA-Z0-9])" + escaped + "(?=[^a-zA-Z0-9]|$)"));
                }
            }
            matcherList.add(new CompiledMatcher(s, patterns));
        }
        this.matchers = List.copyOf(matcherList);
    }

    public List<CatalogSkill> search(String query, int limit) {
        if (query == null || query.isBlank()) {
            return catalog.stream().limit(limit).toList();
        }
        String q = query.trim().toLowerCase();
        return catalog.stream()
                .filter(s -> s.name().toLowerCase().contains(q) ||
                        s.aliases().stream().anyMatch(a -> a.toLowerCase().contains(q)))
                .sorted(Comparator.comparingInt(s -> {
                    if (s.name().equalsIgnoreCase(q)) return 0;
                    if (s.name().toLowerCase().startsWith(q)) return 1;
                    return 2;
                }))
                .limit(limit)
                .toList();
    }

    public Optional<CatalogSkill> findByName(String name) {
        if (name == null) return Optional.empty();
        return Optional.ofNullable(byNormalizedName.get(name.trim().toLowerCase()));
    }

    public List<CatalogSkill> matchInText(String text) {
        if (text == null || text.isBlank()) return List.of();
        Set<CatalogSkill> matched = new LinkedHashSet<>();
        for (CompiledMatcher m : matchers) {
            for (Pattern p : m.patterns()) {
                if (p.matcher(text).find()) {
                    matched.add(m.skill());
                    break;
                }
            }
        }
        return new ArrayList<>(matched);
    }

    private static List<CatalogSkill> initCatalog() {
        List<CatalogSkill> list = new ArrayList<>();

        // Languages
        add(list, "Python", "language", "python", "python3", "py");
        add(list, "JavaScript", "language", "javascript", "js", "ecmascript");
        add(list, "TypeScript", "language", "typescript", "ts");
        add(list, "Java", "language", "java", "jdk");
        add(list, "Go", "language", "go", "golang");
        add(list, "C++", "language", "c++", "cpp", "cplusplus");
        add(list, "C#", "language", "c#", "csharp", "c sharp");
        add(list, "C", "language", "c programming", "c language");
        add(list, "Rust", "language", "rust", "rustlang");
        add(list, "Ruby", "language", "ruby");
        add(list, "PHP", "language", "php");
        add(list, "Kotlin", "language", "kotlin");
        add(list, "Swift", "language", "swift");
        add(list, "Dart", "language", "dart");
        add(list, "Scala", "language", "scala");
        add(list, "R", "language", "r programming", "r language");
        add(list, "SQL", "language", "sql");
        add(list, "HTML", "language", "html", "html5");
        add(list, "CSS", "language", "css", "css3");
        add(list, "Bash", "language", "bash", "shell scripting", "sh");
        add(list, "GraphQL", "language", "graphql");
        add(list, "Solidity", "language", "solidity");
        add(list, "MATLAB", "language", "matlab");
        add(list, "Perl", "language", "perl");
        add(list, "Elixir", "language", "elixir");
        add(list, "Erlang", "language", "erlang");
        add(list, "Clojure", "language", "clojure");
        add(list, "Haskell", "language", "haskell");
        add(list, "Lua", "language", "lua");
        add(list, "Verilog", "language", "verilog");
        add(list, "SystemVerilog", "language", "systemverilog");
        add(list, "VHDL", "language", "vhdl");

        // Frameworks & Libraries
        add(list, "React", "framework", "react", "react.js", "reactjs");
        add(list, "React Native", "framework", "react native");
        add(list, "Next.js", "framework", "next.js", "nextjs", "next");
        add(list, "Node.js", "framework", "node.js", "nodejs", "node");
        add(list, "Express", "framework", "express", "express.js", "expressjs");
        add(list, "Spring Boot", "framework", "spring boot", "springboot");
        add(list, "Spring", "framework", "spring framework");
        add(list, "FastAPI", "framework", "fastapi", "fast api");
        add(list, "Django", "framework", "django");
        add(list, "Flask", "framework", "flask");
        add(list, "Vue", "framework", "vue", "vue.js", "vuejs");
        add(list, "Angular", "framework", "angular", "angularjs");
        add(list, "Svelte", "framework", "svelte");
        add(list, ".NET", "framework", ".net", "dotnet", "asp.net");
        add(list, "Rails", "framework", "rails", "ruby on rails");
        add(list, "Laravel", "framework", "laravel");
        add(list, "Flutter", "framework", "flutter");
        add(list, "Tailwind CSS", "framework", "tailwind", "tailwindcss");
        add(list, "Bootstrap", "framework", "bootstrap");
        add(list, "Redux", "framework", "redux", "redux toolkit");
        add(list, "gRPC", "framework", "grpc");

        // Databases
        add(list, "PostgreSQL", "database", "postgresql", "postgres");
        add(list, "MySQL", "database", "mysql");
        add(list, "MongoDB", "database", "mongodb", "mongo");
        add(list, "Redis", "database", "redis");
        add(list, "Elasticsearch", "database", "elasticsearch", "elastic search");
        add(list, "SQLite", "database", "sqlite");
        add(list, "DynamoDB", "database", "dynamodb");
        add(list, "Cassandra", "database", "cassandra");
        add(list, "Oracle DB", "database", "oracle db", "oracle database");
        add(list, "Neo4j", "database", "neo4j");
        add(list, "Snowflake", "database", "snowflake");
        add(list, "BigQuery", "database", "bigquery");
        add(list, "Kafka", "database", "apache kafka", "kafka");
        add(list, "RabbitMQ", "database", "rabbitmq");

        // Cloud & DevOps
        add(list, "AWS", "cloud_devops", "aws", "amazon web services");
        add(list, "Azure", "cloud_devops", "azure", "microsoft azure");
        add(list, "Google Cloud", "cloud_devops", "gcp", "google cloud platform", "google cloud");
        add(list, "Docker", "cloud_devops", "docker", "containerization");
        add(list, "Kubernetes", "cloud_devops", "kubernetes", "k8s");
        add(list, "Terraform", "cloud_devops", "terraform");
        add(list, "Ansible", "cloud_devops", "ansible");
        add(list, "Linux", "cloud_devops", "linux", "unix");
        add(list, "CI/CD", "cloud_devops", "ci/cd", "continuous integration", "github actions", "gitlab ci", "jenkins");
        add(list, "Nginx", "cloud_devops", "nginx");

        // ML & AI
        add(list, "PyTorch", "ml_ai", "pytorch");
        add(list, "TensorFlow", "ml_ai", "tensorflow");
        add(list, "Scikit-Learn", "ml_ai", "scikit-learn", "sklearn");
        add(list, "OpenCV", "ml_ai", "opencv");
        add(list, "Pandas", "ml_ai", "pandas");
        add(list, "NumPy", "ml_ai", "numpy");
        add(list, "Keras", "ml_ai", "keras");
        add(list, "Hugging Face", "ml_ai", "hugging face", "transformers");
        add(list, "LangChain", "ml_ai", "langchain");
        add(list, "LLMs", "ml_ai", "llm", "large language models", "prompt engineering");
        add(list, "NLP", "ml_ai", "nlp", "natural language processing");
        add(list, "Computer Vision", "ml_ai", "computer vision", "cv");

        // Tools
        add(list, "Git", "tool", "git", "github", "gitlab");
        add(list, "Postman", "tool", "postman");
        add(list, "Jira", "tool", "jira");
        add(list, "Figma", "tool", "figma");
        add(list, "VS Code", "tool", "vs code", "vscode");
        add(list, "Maven", "tool", "maven");
        add(list, "Gradle", "tool", "gradle");

        // Concepts
        add(list, "REST APIs", "concept", "rest", "restful", "rest api");
        add(list, "Microservices", "concept", "microservices", "microservice architecture");
        add(list, "System Design", "concept", "system design", "distributed systems");
        add(list, "Data Structures & Algorithms", "concept", "dsa", "data structures", "algorithms");
        add(list, "Object-Oriented Programming", "concept", "oop", "object oriented");
        add(list, "Agile", "concept", "agile", "scrum", "kanban");
        add(list, "TDD", "concept", "tdd", "test driven development", "unit testing");

        return list;
    }

    private static void add(List<CatalogSkill> list, String name, String category, String... aliases) {
        List<String> allAliases = new ArrayList<>();
        allAliases.add(name);
        for (String a : aliases) {
            if (!a.equalsIgnoreCase(name)) allAliases.add(a);
        }
        list.add(new CatalogSkill(name, category, allAliases));
    }
}
