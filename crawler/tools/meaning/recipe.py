"""Texts for matching by meaning. No model and no packages here, so GitHub can test this file.

RECIPE names the job text rules below. Change it with every change that gives a job another text.
Then all job vectors are made again, and the profile table must be fitted again (refit.sh).
"""

import re

MODEL = "BAAI/bge-small-en-v1.5"
RECIPE = "r1"
SIZE = 384
QUERY = "Represent this sentence for searching relevant passages: "

# Headings that end the useful part: company, benefits, legal, application process.
DROP = re.compile(
    r"\b(who we are|about us|about the company|company overview|our company|our mission|"
    r"our values|our purpose|our culture|benefits|perks|what we offer|what we can offer|"
    r"we offer|why join|why you.?ll (love|like)|why work|equal (employment )?opportunit|eeo|"
    r"diversity|inclusion|inclusive|accommodation|accessibility|disclaimer|fraud|privacy|"
    r"compensation|salary|pay transparency|total rewards|how to apply|application process|"
    r"interview process|hiring process|recruit|background (check|screening)|relocation|travel|"
    r"work (shift|schedule|environment|model)|shift|job (type|id|family|level|category|"
    r"schedule)|time type|employment type|remote type|language|certifications? required|"
    r"location|office|date posted|let.?s (stay|build)|to learn more|health|wellbeing|wellness|"
    r"life at|stay connected|personal . professional development|what you can expect|"
    r"how we (look|work)|what you.?ll (gain|get)|what.?s in it for you|"
    r"environmental conditions|posting statement|master skill list|ready to turn)\b",
    re.I,
)
ABOUT_COMPANY = re.compile(
    r"^(about (?!the (role|job|position|team|opportunity)|you\b|this (role|job)|role|job)|"
    r"why )",
    re.I,
)
REQUIRED = re.compile(
    r"(qualif|requirement|required|must.have|skills|experience|what (we.?re|we are) looking|"
    r"what you.?(ll)? (need|bring)|who you are|about you|you have|you.?ll bring|desired|"
    r"expertise|knowledge|competenc|education|need to see|background|profile|preferred|"
    r"nice.to.have|good.to.have|bonus|ideal candidate|minimum|basic|stand out|looking for|"
    r"we look for|a plus)",
    re.I,
)
DUTY = re.compile(
    r"(responsibilit|what you.?(ll| will)? ?(do|be doing|own|work)|you will|dut(y|ies)|"
    r"the role|role (overview|summary|description|purpose)|about (the |this )?(role|job|"
    r"position)|job (description|summary|overview|purpose)|position (overview|summary)|"
    r"your impact|day in the life|day.to.day|key (tasks|areas|deliver)|what will you do|"
    r"the opportunity|make an impact|overview|summary|scope|accountab|in this role|mission|"
    r"objectives|functions|description)",
    re.I,
)
PREFERRED = re.compile(
    r"(preferred|nice.to.have|good.to.have|bonus|desirable|a plus|stand out|added advantage|"
    r"optional)",
    re.I,
)
# Single lines without a word about the work.
NOISE = re.compile(
    r"(equal opportunity|regardless of|without regard|race, (color|colour)|sexual orientation|"
    r"gender identity|protected veteran|reasonable accommodation|health insurance|"
    r"medical (insurance|cover)|paid (time off|leave|holidays)|provident fund|gratuity|"
    r"parental leave|maternity|stock options|esops?\b|competitive (salary|compensation|pay)|"
    r"flexible (working hours|work hours)|free (meals|lunch|snacks)|gym membership|https?://|"
    r"www\.|@\w+\.\w+|recruitment (fee|fraud)|never ask|applicants? (for employment|"
    r"will receive)|all qualified applicants|background (check|verification)|click (here|"
    r"apply)|privacy (policy|notice)|founded in|headquarter|fortune \d+|series [a-e]\b|"
    r"we.?re backed|backed by|funding|our (customers|clients|people|culture|values|mission|"
    r"vision)|we (value|celebrate|believe|embrace|foster|are committed))",
    re.I,
)
BULLET = re.compile(r"^\s*[-•*·●▪◦○➢✓–]+\s*")
OTHER_ABOUT = re.compile(r"about (?!the|this|role|job)", re.I)

# Fields, not job titles: "security engineer" pulled compliance analysts to engineering jobs.
FIELDS = {
    "software_general": "software development",
    "devops_cloud": "DevOps and cloud",
    "it_systems": "IT systems and support",
    "backend": "backend development",
    "ai_ml": "machine learning and AI",
    "data_engineering": "data engineering",
    "qa_test": "software testing and QA",
    "product_management": "product management",
    "security": "cybersecurity",
    "full_stack": "full stack development",
    "frontend": "frontend development",
    "data_analytics": "data analytics",
    "solutions_architecture": "solutions architecture",
    "data_science": "data science",
    "engineering_management": "engineering management",
    "design_verification": "design verification",
    "technical_program": "technical program management",
    "embedded_firmware": "embedded firmware",
    "ui_ux": "UI UX and product design",
    "mobile": "mobile app development",
    "asic_digital_design": "ASIC digital design",
    "analog_mixed_signal": "analog and mixed signal design",
    "board_hardware": "hardware board design",
    "physical_design": "chip physical design",
    "hardware_general": "hardware engineering",
    "dft": "design for test",
    "cad_eda": "CAD and EDA",
    "semiconductor_process": "semiconductor process",
    "devrel_techwriting": "technical writing",
    "post_silicon_validation": "post silicon validation",
    "fpga": "FPGA design",
}


def _heading(line):
    if BULLET.match(line) or len(line) > 75:
        return False
    return line.endswith(":") or not re.search(r"[.;,]$", line) and len(line.split()) <= 9


def sections(text):
    """[(kind, line)] with kind intro, duty, req or pref. Dropped parts are missing."""
    kind = "intro"
    kept = []
    for raw in text.split("\n"):
        line = raw.strip()
        if not line or not re.search(r"\w", line):
            continue
        if _heading(line):
            title = line.rstrip(":")
            if PREFERRED.search(title):
                kind = "pref"
                continue
            if DUTY.search(title) and not OTHER_ABOUT.match(title):
                kind = "duty"
                continue
            if REQUIRED.search(title):
                kind = "req"
                continue
            if DROP.search(title) or ABOUT_COMPANY.match(title):
                kind = "drop"
                continue
        if kind == "drop" or NOISE.search(line):
            continue
        kept.append((kind, BULLET.sub("", line)))
    return kept


def _join(lines, limit):
    text = ""
    for line in lines:
        if len(text) + len(line) > limit:
            text += line[: max(0, limit - len(text))]
            break
        text += line + ("" if line.endswith((".", ":", ";")) else ".") + " "
    return text.strip()


def job_text(title, text):
    """Title, duties and requirements of one posting."""
    parts = {"intro": [], "duty": [], "req": [], "pref": []}
    for kind, line in sections(text):
        parts[kind].append(line)
    duties = parts["duty"] or parts["intro"]
    return title.strip() + ". " + _join(duties[:40], 1300) + " " + _join(parts["req"], 1300)


def profile_text(roles, skills):
    """The text the profile table copies. Only target roles and canonical skills."""
    fields = ", ".join(FIELDS[role] for role in roles)
    parts = [part for part in (fields, "Skills: " + ", ".join(skills) if skills else "") if part]
    return QUERY + ". ".join(parts)


def pack(numbers):
    """One signed byte per number. Only the direction of a vector matters, so each has its own scale."""
    if len(numbers) != SIZE:
        raise ValueError("wrong vector size")
    largest = max(abs(n) for n in numbers)
    if not 0 < largest < float("inf"):
        raise ValueError("unusable vector")
    return bytes(round(n * 127 / largest) & 0xFF for n in numbers)
