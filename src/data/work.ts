export type WorkExpr = {
  from: string;
  to?: string;
  title: string;
  company: string;
  link?: string;
  bullets: string[];
  tech: string[];
};

export const workExprs: WorkExpr[] = [
  {
    from: "Oct 2026",
    title: "Senior Associate Software Engineer",
    company: "PwC",
    link: "https://www.pwc.com",
    bullets: [],
    tech: [],
  },
  {
    from: "Jun 2025",
    to: "Sep 2026",
    title: "Sr. Security Full-Stack Software Engineer",
    company: "Orange Cyberdefense",
    link: "https://www.orangecyberdefense.com",
    bullets: [
      "Automated infrastructure provisioning with Ansible and ran containerized services and PostgreSQL in production.",
      "Built Python integrations with enterprise security systems and ElasticSearch-powered search to sharpen threat detection.",
      "Modernized legacy Angular apps and built internal tools that made fellow developers faster.",
    ],
    tech: [
      "Python",
      "Angular",
      "Ansible",
      "ElasticSearch",
      "Docker",
      "PostgreSQL",
      "RSyslog",
      "Microservices",
      "TypeScript",
      "JavaScript",
      "LDAP",
      "Git",
      "GitLab",
    ],
  },
  {
    from: "Mar 2023",
    to: "Mar 2025",
    title: "Back-End Developer",
    company: "Arab African International Bank",
    link: "https://aaib.com",
    bullets: [
      "Built and maintained critical distributed systems in Go and NestJS (gRPC, RabbitMQ) for internal and public use.",
      "Created shared tooling and conventions so teams could ship consistently and communicate better.",
      "Helped design the architecture of a major platform project.",
    ],
    tech: [
      "Microservices",
      "Go",
      "gRPC",
      "Protobuf",
      "NestJS",
      "Node",
      "ExpressJs",
      "TypeScript",
      "JavaScript",
      "RabbitMQ",
      "Jest",
      "GraphQL",
      "LDAP",
      "Docker",
      "Makefile",
      "Bazel",
      "Prettier",
      "ESLint",
      "Pug",
      "MJML",
      "Git",
      "GitLab",
    ],
  },
  {
    from: "Jun 2024",
    to: "Feb 2025",
    title: "Full-Stack Software Engineer",
    company: "What's Cookin",
    link: "https://whatscookin.us",
    bullets: [
      "Designed and shipped product features and tuned SQL queries for performance.",
      "Built secure data models with ComposeDB and DID-based authentication.",
      "Migrated a Python data pipeline to real-time microservices and made the React front-end more interactive.",
    ],
    tech: [
      "Microservices",
      "ExpressJs",
      "Node",
      "Python",
      "ReactJs",
      "TypeScript",
      "JavaScript",
      "Docker",
      "Prettier",
      "ESLint",
      "Git",
      "GitHub",
    ],
  },
];
