# Knowledge Graph for AuthN and AuthZ (Content-Aware Document Scanner)

This document describes the schema design and key functions required to build, update, and query an identity and access management Knowledge Graph. This graph uses content-aware classification to dynamically derive access rules by scanning a multi-format document repository.

---

## 1. Graph Data Model (Nodes & Edges)

### Nodes (Vertices)
- **`Identity`**: Represents a User or Service Account.
- **`Group`**: Represents organizational units or user groups (e.g., `HR`, `Engineering`).
- **`Resource`**: Represents files (`.doc`, `.xls`, `.xml`, `.json`, `.txt`, `.png`, `.jpeg`, etc.), directories, or **virtual/partitioned sub-resources** (e.g., user-specific chunks of a multi-tenant log file).
- **`Tenant`**: Represents logical tenant boundaries (e.g., `TenantA`, `TenantB`).
- **`SensitivityLabel`**: Represents data classifications (e.g., `Public`, `Internal`, `Confidential`, `Restricted`).
- **`Entity`**: Represents extracted sensitive markers (e.g., `PII`, `FinancialData`, `ProjectName`, `SourceCode`).

### Edges (Relationships)
- **`MemberOf`**: `Identity` $\rightarrow$ `Group` (defines group memberships).
- **`ChildOf`**: `Resource` $\rightarrow$ `Resource` (defines directory hierarchies, and virtual partition $\rightarrow$ physical file hierarchy).
- **`BelongsToTenant`**: `Identity` $\rightarrow$ `Tenant` and `Resource` (or Virtual Resource Partition) $\rightarrow$ `Tenant`.
- **`HasClassification`**: `Resource` $\rightarrow$ `SensitivityLabel` (derived classification status).
- **`ContainsEntity`**: `Resource` $\rightarrow$ `Entity` (links documents to detected sensitive entities).
- **`AllowedAccess`**: `Group` (or `Identity`) $\rightarrow$ `SensitivityLabel` (policy boundary: e.g., only the `HR` group is `AllowedAccess` to `Confidential` labels).
- **`GrantsExplicitAccess`**: `Identity` (or `Group`) $\rightarrow$ `Resource` (represents hard-coded, filesystem-level ACL permissions).

---

## 2. Supporting Data Structures

To support content-aware ingestion and multi-tenant partitioning, the scanner uses these definitions:

```go
type FileInfo struct {
	Path       string
	Format     string    // e.g., "pdf", "png", "xlsx", "log"
	Size       int64
	ModifiedAt time.Time
}

type DetectedEntity struct {
	Type       string    // e.g., "SSN", "CreditCard", "ProjectCodename", "TenantID", "UserID"
	Value      string    // e.g., "XXX-XX-XXXX", "Project Orion", "tenant-abc", "user-123"
	Confidence float64   // Extraction confidence score
}

type DocumentMetadata struct {
	Owner       string
	Author      string
	Title       string
	Labels      []string
	CustomField map[string]string
}

type AccessControlEntry struct {
	Identity string
	Action   string      // e.g., "Read", "Write", "Owner"
}

type ContentPartition struct {
	PartitionKey  string     // e.g., "tenant-abc" or "user-123"
	RawContent    string     // The filtered log lines or document section
	ByteOffsetStart int64
	ByteOffsetEnd   int64
}
```

---

## 3. Key Functions Required to Build the Graph (Content-Aware Ingestion)

These functions scan the repository, extract raw content, classify the contents, partition multi-tenant structures, and construct/sync the graph.

### A. Document Parsing & Content Extraction
- **`ScanRepository(rootPath string) -> []FileInfo`**
  Walks the tree to identify files, formats, and structural hierarchy.
- **`ExtractTextContent(file FileInfo) -> string`**
  Handles text extraction from documents (`.doc`, `.xls`, `.xml`, `.json`, `.txt`). Runs OCR parsing on images (`.png`, `.jpeg`) to extract embedded textual characters.
- **`DetectEntities(textContent string) -> []DetectedEntity`**
  Scans text via regex, Named Entity Recognition (NER), or LLMs to identify sensitive entities (PII, FinancialData, internal codenames, User/Tenant IDs).
- **`ExtractMetadata(file FileInfo) -> DocumentMetadata`**
  Parses system properties, file EXIF data, or embedded Office/XML headers.

### B. Multi-Tenant Partitioning
- **`IdentifyTenants(entities []DetectedEntity) -> []string`**
  Processes extracted entities to return all unique Tenant/User IDs found within a document or log file.
- **`PartitionMultiTenantContent(file FileInfo, textContent string, tenantIds []string) -> []ContentPartition`**
  Parses and segments a physical file (e.g. line-by-line log analysis) into separate virtual chunks (`ContentPartition`), separating data records matching each tenant.

### C. Classification Engine
- **`ClassifyContent(metadata DocumentMetadata, entities []DetectedEntity) -> SensitivityLabel`**
  Applies classification policies to decide the correct `SensitivityLabel` (e.g., if PII count > 5, classify as `Restricted`).

### D. Graph Sync & Reconstitution
- **`SyncResourceHierarchy(files []FileInfo)`**
  Maintains the directory tree structure via `ChildOf` edges.
- **`SyncVirtualPartitions(physicalResourceId string, partitions []ContentPartition)`**
  Creates virtual `Resource` nodes representing each partitioned section and links them via `ChildOf` to the parent physical file. Binds each virtual resource to its respective `Tenant` node using `BelongsToTenant` edges.
- **`SyncDerivedClassification(resourceId string, label SensitivityLabel, entities []DetectedEntity)`**
  Saves the classification state by creating `HasClassification` and `ContainsEntity` edges.
- **`SyncExplicitPermissions(filePath string, entries []AccessControlEntry)`**
  Binds system-level ACLs via `GrantsExplicitAccess` edges.

---

## 4. Key Functions Required to Query the Graph (Access Control & Auditing)

These functions resolve permissions and identify compliance issues by evaluating explicit ACLs, content-aware policies, and tenant isolation constraints.

### A. Authorization Resolution (AuthZ)
- **`CheckAccess(identityId string, resourceId string, action string) -> bool`**
  Evaluates permission by checking:
  1. **Tenant Isolation Check:** If the target `Resource` (or virtual partition) is linked to a `Tenant` node, verify that the `Identity` has a matching `BelongsToTenant` relationship. If not, access is denied.
  2. **Explicit Check:** Does the user (or their groups) hold an explicit `GrantsExplicitAccess` edge on the resource or its parent folders?
  3. **Content-Aware Check:** Does the user's groups have `AllowedAccess` to the `SensitivityLabel` associated with the target resource?
  *(All constraints must be satisfied to grant access).*

### B. Auditing and Inspection
- **`ExplainAccessPath(identityId string, resourceId string) -> []Path`**
  Traces and returns paths explaining why access is permitted or denied, outlining group memberships, tenant boundaries, explicit ACLs, and content-classification bounds.
- **`FindComplianceViolations() -> []Violation`**
  Queries the graph to find security violations where a user/group has access to a physical resource (like a raw log file) but contains multi-tenant records violating tenant boundary configurations.

---

## 5. Guardrail Hooks (AI Agent Input & Output Filtering)

These interceptor hooks prevent unauthorized content retrieval and data exposure during interactions with an autonomous AI agent or LLM.

### A. Before Agent Execution (Input Guardrails)
- **`FilterUserQuery(query string, identityId string) -> string`**
  Intercepts the user query before the agent processes it. Sanitizes or redacts references to unauthorized file names, directories, or Tenant IDs based on the requesting identity's graph permissions.
- **`ValidateContextSources(retrievedResources []string, identityId string) -> []string`**
  Verifies that every file path or document reference proposed for the agent's context window is fully authorized via `CheckAccess`. Stalls or drops references to unauthorized files before they reach the agent.

### B. After Agent Execution (Output Guardrails)
- **`ScanOutputForLeakage(agentOutput string, identityId string) -> string`**
  Inspects the text output generated by the AI agent. Compares output details (e.g. extracted strings, tables, logs) against the user's tenant membership and classification policies. Redacts unauthorized sensitive entities (like another tenant's log lines or PII values) before returning the final response to the user.
- **`ValidateAgentOutputPolicy(agentOutput string, retrievedResources []string, identityId string) -> bool`**
  Verifies that the agent did not bypass authorization filters to synthesize information from unauthorized resources. Triggers an alert or blocks the response if a policy violation is detected.
