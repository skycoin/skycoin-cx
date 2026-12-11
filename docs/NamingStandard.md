# Naming standard

Approved by the lead developer on 2026-12-03. The Naming section of [AGENTS.md](../AGENTS.md) states the rules in short, [NamingPlan.md](NamingPlan.md) tracks the Go renames, and `make check-names` enforces the rules a tool can check.

## Purpose

This document is the naming standard for the CX code, skycoin-cx and skycoin-cx-agents, and states the source behind each rule. A name is accepted when it passes every rule. A name that is challenged is defended by citing the rule and its source, or it is changed and the rule is corrected, so the same name is not argued twice. The document has five sections:

- The sources lists each source once, with what it establishes.
- The rules states each rule, the sources that support it, and an example from this code.
- The structure rules states how projects, systems and objects are named, numbered and allowed to import each other.
- The conflicts records where the sources disagree and which side this standard takes, and why.
- The procedure describes how a name is checked before it is proposed.

## The sources

This section lists the sources the rules cite. Each entry says what the source shows.

- S1, Hofmeister, Siegmund and Holt, "Shorter identifier names take longer to comprehend", IEEE SANER 2017, pages 217 to 227, extended in Empirical Software Engineering 24 (2019), 417 to 443, DOI 10.1007/s10664-018-9621-x. In a controlled experiment, developers found defects about 20 percent faster when identifiers were full words than when they were abbreviations or single letters.
- S2, Lawrie, Morrell, Feild and Binkley, "What's in a name? A study of identifiers", ICPC 2006, extended as "Effective identifier names for comprehension and memory", Innovations in Systems and Software Engineering, 2007. In a study of over 100 programmers, full-word identifiers gave the best comprehension. In many cases a well-chosen abbreviation was not significantly worse.
- S3, Deissenboeck and Pizka, "Concise and consistent naming", Software Quality Journal 14 (2006), 261 to 282, DOI 10.1007/s11219-006-9219-1. It models names and concepts as a one-to-one mapping and shows that synonyms (two names for one concept) and homonyms (one name for two concepts) increase comprehension effort. It also states that whether a name is correct is a semantic property that no tool can check automatically.
- S4, Arnaoudova, Di Penta and Antoniol, "Linguistic antipatterns: what they are and how developers perceive them", Empirical Software Engineering 21 (2016), 104 to 158. It catalogs 17 ways in which a name says something the code does not do, such as a name that suggests one value when the declaration holds several. Most developers surveyed judged these to be poor practice.
- S5, studies of language models reading code with names removed or misleading: "How does naming affect LLMs on code analysis tasks?" (arXiv 2307.12488) and "When names disappear: revealing what LLMs actually understand about code" (arXiv 2510.03178). Model performance drops when identifiers are renamed to carry no meaning or the wrong meaning, because the models lean on names. "On the lexical superstition of large language models for code comprehension" (arXiv 2609.26388) cautions that the size of the drop depends on the task and the model.
- S6, Microsoft, Framework Design Guidelines, General Naming Conventions (learn.microsoft.com/dotnet/standard/design-guidelines/general-naming-conventions). It says to choose easily readable names, to favor readability over brevity, and not to use abbreviations or contractions, for example GetWindow rather than GetWin. Only widely accepted acronyms are allowed.
- S7, Robert C. Martin, Clean Code (2008), chapter 2, "Meaningful names". Info and Data are noise words that add a distinction without adding meaning: ProductInfo and ProductData beside Product say nothing more than Product. The chapter also asks for one word per concept and for searchable names.
- S8, GNOME developer documentation, "Namespacing" (developer.gnome.org/documentation/guidelines/programming/namespacing.html). Every type takes the project namespace as a prefix, and function names are formed as namespace, then object, then operation, for example gtk_widget_show and wbl_schema_new.
- S9, the Google Java Style Guide, section 5.2 (google.github.io/styleguide/javaguide.html), and Oracle's Java Code Conventions, section 9. Class names are nouns or noun phrases, and method names are verbs or verb phrases.
- S10, Eric Evans, Domain-Driven Design (2003), Ubiquitous Language, as summarized by Martin Fowler (martinfowler.com/bliki/UbiquitousLanguage.html). The team builds one rigorous vocabulary, uses it in speech and in code, and resolves ambiguity in the vocabulary rather than in each name.
- S11, this project's own rules. Synth set these in the skycoin-cx group between 2026-11-19 and 2026-12-03: names are verbose, specific and lexicographically prefixed, subject first, for example ProgramCompile; there are no generic names such as Error, Code or Unwrap; Message and tool name were rejected as vague; and a name must say what kind of thing it is, answering what kind of tool, a tool for what, and whether it is an MCP tool. On 2026-12-03 he chose "Java style but with lexicographic common prefixing; add/remove is at end": a name takes the Java class-name form (UpperCamelCase noun phrase), subject first so related names share a prefix, and the verb is the last word, as in AgentChatUserRequestQueueAdd and AgentChatUserRequestQueueRemove. On 2026-12-05 he added "Test names must be strictly seperated": one name holds one concept, so a variable that holds a test name never also holds a chain or other name. On 2026-12-10 he rejected Log, Record and Checkpoint as vague, and for the file operation journal chose "FileLogRe, FileLogUn for shorter name": Re means redo only, the forward-only sequence of operations, and Un means undoable, the sequence that keeps both the redo and the undo of each operation, as in FileLogReOperationSequence and FileLogUnOperationPairSequence.
- S12, Synth's structure rules of 2026-12-11 in the skycoin-cx group, stated as R11 to R20 below. Quoted words are his.

## The rules

This section states each rule with its sources and an example.

- R1, whole words. Every word in a name is a whole English word. The only exceptions are the usual acronyms Cx, Json, Url, Udp, Gid and Utf8, which the glossary also lists, and the owner's short forms Re (redo only) and Un (undoable) for file operation journals (S11, 2026-12-10). Sources are S1, S2 and S6. Example: AgentChatConversationIdentifier, not ChatId.
- R2, no noise words. These words are never used: Data, Info, Item, Thing, Stuff, Misc, Manager, Handler, Helper, Util, Process, Do, Tmp, Temp and Message. Value, Result, Object, Tool and Name name real concepts in a compiler and VM, so they are used only together with what they belong to (ConstantValue, FunctionResult, ObjectDef), never alone or with only a type word (value, valueStr, resultI32). The owner chose this scope on 2026-12-03 (option a of the question put to the group). Each adds a distinction without meaning (S7), names more than one concept (S3), or takes its most common public meaning in a model's training data (S5, S11). Example: AgentChatUserRequestText, not MessageText.
- R3, one concept, one word, in both directions. A word keeps one meaning across the codebase, and a concept has one word. A single name, including a local or loop variable, holds one concept, so two kinds of name never share one variable. Sources are S3, S7, S10 and S11. Example: the text a person sends is always a UserRequest, never also a Query, Prompt or Input.
- R4, subject first, general to specific. A name is built as namespace or system, then subsystem, then object, then property, then representation. Related names then sort and search together. Sources are S8 and S11. Example: AgentFileSystemPathSandboxText and AgentFileSystemPathHostText sort next to each other.
- R5, types are noun phrases and functions end with their verb, the owner's explicit choice (S11, 2026-12-03). Sources are S9 for the noun and verb split and S8 for verb-last ordering inside a subject-first name. Example: AgentChatReplyQueue.ReplyPush, and ProgramCompile.
- R6, the last word names the representation. It comes from the closed list Text, Name, Identifier, Url, JsonText, Code, Count, Index, Bytes, Seconds, Milliseconds, Nanoseconds and Gid. A quantity carries its unit. Nanoseconds was added on 2026-12-05 for elapsed times read from time.Since, pending Synth's answer on the other time units. Source is S4: a name must not suggest a different kind of value than the one it holds. Example: TimeoutMilliseconds, not Timeout.
- R7, say the kind and the owner. A name says what kind of thing it is and who produces it, not only its direction. Sources are S11 ("what kind of tool, tool for what") and S4. Example: AgentBuiltinToolCallOutputText, not ToolResult. AgentChatReplyText, not OutboundText.
- R8, every word is in the glossary. The glossary defines each word once, and a name that uses an undefined word is rejected until the word is defined. Sources are S10 and S3. Because S3 notes that correctness is semantic, the glossary is where a human approves meaning, and the tool only checks membership.
- R9, a name is unique and searchable. No two declarations share a full name, so a word-bounded search finds one thing. Source is S7.
- R10, wire words are held, not renamed. A word fixed by a protocol or file format, such as tool_use or ++model, stays as it is in data and is held in a typed value whose name follows these rules. Renaming it would break programs outside the repository. Source is this repository's AGENTS.md rule never to rename anything that leaves the process.

## The structure rules

Synth set these rules on 2026-12-11 (S12). They govern the names of projects, systems and objects, such as modules, package folders, CX packages and CX files, and the imports between them. Identifiers inside the code keep the UpperCamelCase form of R4 and R5. Where an earlier rule or example disagrees, the rule here wins.

- R11, three levels. A name is "project", "project.system" or "project.system.object". The dot separates levels and is used for nothing else, so a name has at most two dots, and one for project.system. Words inside one level are joined with a hyphen, as in cxos.file-log.re and cxos.network-ordered. Every name starts with its project, and "Project missing as prefix" is a defect. An org prefix such as skycoin. is dropped, because it adds a dot.
- R12, "related things share prefix, not folder." Systems are "separate, independent". Grouping comes from the shared name prefix, not from nesting folders.
- R13, "No cross imports allowed." A system never imports another system of the same project. Objects inside one system may depend on each other.
- R14, "Minimal and constant depth of import." The import chain is as short as it can be, and the same length for items at the same level.
- R15, a lower item never imports a higher one. Projects and systems are numbered in import order, as 01, 01.01, 01.02, 02 and so on, so an item imports only items with a smaller number.
- R16, cycles are banned.
- R17, the number order (import order) and the lexicographic, general to specific name order (R4) agree. An item where they disagree is banned until a rename or a reorder resolves it.
- R18, cross-layer imports inside a project, which skip a layer, are discouraged.
- R19, clean core. The CX compiler and interpreter are pure. They use no file system, no network and no OS. The caller fills a struct and feeds it in. The Go CLI may open files, gather them and inject them, "as needed for bootstrap".
- R20, vague names are rejected. Synth rejected these on 2026-12-11. cx-driver became cxos. cxshell became shellscript. blockimage breaks the prefix rule (R11) and became cxos.file-block. program is "shit lang, vague", so cx.program, programhost and ProgramRun are not used. Each is an example of a name that says neither its project nor what it does.

The agreed projects, in import order, are these.

| Number | Project | Systems |
|---|---|---|
| 01 | cxos | the base drivers file, file-log, file-block, host-execution, input, network-ordered, network-stream, network-unordered, render and terminal. cxos imports nothing |
| 02 | websh | |
| 03 | cx | |
| 04 | cx-server | |
| 05 | cx-agent | |
| 06 | cx-playground | |

These rules supersede the following.

- The example ProgramCompile of S11 and R5, and the names CXProgramNew and ProgramCompile in [NamingWorkflow.md](NamingWorkflow.md), use the word program, which R20 rejects. They stay examples of word order only, and new names do not use program.
- The package folder form `t<N>-cx-<layer>-<subject>` and the CX file form `N00202-tui-terminal-input-line-read.cx` of NamingWorkflow.md join levels with hyphens and carry a tier number. Under R11 the levels are joined with dots and hyphens join words inside one level. Existing folders and files are renamed in their own changes, as AGENTS.md requires for renames.
- The tier number of a package (Conventions.md, rule 1) is one plus the highest tier it imports. It is a depth, not the import order number of R15. Where the two disagree, R15 orders projects and systems.
- R10 holds names that leave the process. The library name cxshell leaves the process, as programs import `sys/cxshell`, yet R20 renames it to shellscript by the owner's decision. The rename is a language change with its own version and changelog entry.

## The conflicts

This section records where the sources disagree, so the choice is deliberate and does not have to be argued again.

- Word order. S6 prefers English reading order and gives HorizontalAlignment as more readable than AlignmentHorizontal. S8 and S11 put the subject first, which is the AlignmentHorizontal order. This standard takes the subject-first order (R4). The reader this code serves is a person or a model searching by prefix and seeing names in sorted lists, and S11 is the owner's explicit rule.
- Abbreviations. S2 found that a well-chosen abbreviation is often no worse than a word, while S1 and S6 favor whole words. This standard takes whole words (R1), because S1 is a later controlled experiment and S5 shows that models lean on names more than people do.
- Length. Long names make long lines. No source sets a length limit. This standard accepts long names and leaves the line breaking to the formatter.

## The procedure

This section describes how a name is checked before it is proposed or committed.

- First, each word of the name is checked against the glossary and the noise list (R1, R2, R8).
- Second, the name is checked for the order namespace, subsystem, object, property, representation (R4), and its last word against the representation list (R6).
- Third, a reader with no context answers what the name holds, who produces it and what kind of thing it is. A wrong or vague answer fails R7.
- For a project, system or object, the levels, dots, prefix and number are checked against R11 to R20, and its imports against R13 to R18. The procedure is in [.claude/skills/cx-naming/review-checklist.md](../.claude/skills/cx-naming/review-checklist.md).
- A proposal to Synth lists each name with the rules it satisfies, so an objection points at a rule. If he objects, either the name breaks a rule and is fixed, or the rule is incomplete and is amended here with his wording as a new S11 entry, so the next name follows the amended rule.
