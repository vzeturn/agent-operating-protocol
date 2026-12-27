//! aop: puts the protocol into a directory, updates it, and takes it out again.
//! No network and no dependency: the texts are inside the program.
use std::{env, fs, path::{Path, PathBuf}, process::ExitCode};

const VERSION: &str = env!("CARGO_PKG_VERSION");
const CORE: &str = include_str!("../../aop/AOP.md");
const MODULES: [(&str, &str); 13] = [
    ("scope", include_str!("../../aop/scope.md")),
    ("plan", include_str!("../../aop/plan.md")),
    ("architecture", include_str!("../../aop/architecture.md")),
    ("code", include_str!("../../aop/code.md")),
    ("test", include_str!("../../aop/test.md")),
    ("review", include_str!("../../aop/review.md")),
    ("security", include_str!("../../aop/security.md")),
    ("data", include_str!("../../aop/data.md")),
    ("release", include_str!("../../aop/release.md")),
    ("operate", include_str!("../../aop/operate.md")),
    ("cost", include_str!("../../aop/cost.md")),
    ("people", include_str!("../../aop/people.md")),
    ("learn", include_str!("../../aop/learn.md")),
];
const BEGIN: &str = "<!-- aop:begin -->";
const END: &str = "<!-- aop:end -->";
const MODULE_PATH: &str = "`aop/<name>.md`";
const BACKUP: &str = ".aop-backup";

const HELP: &str = "aop: the Agent Operating Protocol in a project or a home directory

  aop install [DIR]   put it in, or update it; your own text stays
  aop remove [DIR]    take it out; your own text stays
  aop undo [DIR]      take back the last install or remove
  aop status [DIR]    say which version is there

  --dry-run           say what would change and write nothing
  --file NAME         the file your tool reads (default AGENTS.md)
  --everywhere        for a home directory of a tool: name the modules by their
                      full path, so that they are found from any project

DIR is the current directory when it is left out.";

/// One file as it is and as it will be. None means that there is no such file.
struct Change {
    path: String,
    before: Option<Vec<u8>>,
    after: Option<Vec<u8>>,
}

struct Options {
    command: String,
    dir: PathBuf,
    file: String,
    dry_run: bool,
    everywhere: bool,
}

fn main() -> ExitCode {
    let args: Vec<String> = env::args().skip(1).collect();
    match run(&args) {
        Ok(text) => {
            println!("{text}");
            ExitCode::SUCCESS
        }
        Err(text) => {
            eprintln!("aop: {text}");
            ExitCode::FAILURE
        }
    }
}

fn run(args: &[String]) -> Result<String, String> {
    if args.is_empty() || args.iter().any(|a| a == "--help" || a == "-h" || a == "help") {
        return Ok(HELP.into());
    }
    if args.iter().any(|a| a == "--version") {
        return Ok(format!("aop {VERSION}"));
    }
    let o = options(args)?;
    match o.command.as_str() {
        "install" => finish(&o, install(&o)?),
        "remove" => finish(&o, remove(&o)?),
        "undo" => finish(&o, undo(&o)?),
        "status" => status(&o),
        other => Err(format!("unknown command {other}; see aop --help")),
    }
}

fn options(args: &[String]) -> Result<Options, String> {
    let (mut words, mut file) = (Vec::new(), "AGENTS.md".to_string());
    let (mut dry_run, mut everywhere) = (false, false);
    let mut rest = args.iter();
    while let Some(a) = rest.next() {
        match a.as_str() {
            "--dry-run" => dry_run = true,
            "--everywhere" => everywhere = true,
            "--file" => file = rest.next().ok_or("--file needs a name")?.clone(),
            x if x.starts_with('-') => return Err(format!("unknown option {x}; see aop --help")),
            _ => words.push(a.clone()),
        }
    }
    if words.is_empty() || words.len() > 2 {
        return Err("give one command and at most one directory; see aop --help".into());
    }
    let inside = Path::new(&file).components().all(|c| matches!(c, std::path::Component::Normal(_)));
    if !inside || file.is_empty() || file.starts_with("aop/") || file.starts_with(BACKUP) {
        return Err(format!("--file {file}: give a file inside the directory"));
    }
    let named = PathBuf::from(words.get(1).map_or(".", |s| s.as_str()));
    let dir = named.canonicalize().map_err(|e| format!("{}: {e}", named.display()))?;
    if !dir.is_dir() {
        return Err(format!("{} is not a directory", dir.display()));
    }
    Ok(Options { command: words[0].clone(), dir, file, dry_run, everywhere })
}

/// Reads a file. A missing file is None; a link that leads nowhere is an error.
fn read(path: &Path) -> Result<Option<Vec<u8>>, String> {
    let fault = |e: std::io::Error| format!("{}: {e}", path.display());
    match fs::symlink_metadata(path) {
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(None),
        Err(e) => Err(fault(e)),
        Ok(_) => fs::read(path).map(Some).map_err(fault),
    }
}

/// Finds the block between the markers. A marker counts only when it is alone on its line.
fn block(text: &[u8]) -> Result<Option<(usize, usize)>, String> {
    let (mut begins, mut ends, mut at) = (Vec::new(), Vec::new(), 0);
    for line in text.split_inclusive(|b| *b == b'\n') {
        let word = String::from_utf8_lossy(line);
        match word.trim() {
            BEGIN => begins.push(at),
            END => ends.push(at + line.len()),
            _ => {}
        }
        at += line.len();
    }
    match (begins.as_slice(), ends.as_slice()) {
        ([], []) => Ok(None),
        ([b], [e]) if b < e => Ok(Some((*b, *e))),
        _ => Err(format!("the markers {BEGIN} and {END} must stand there once each, in this order; repair them by hand")),
    }
}

fn install(o: &Options) -> Result<Vec<Change>, String> {
    let path = o.dir.join(&o.file);
    if path.parent().is_some_and(|p| !p.is_dir()) {
        return Err(format!("the directory of {} does not exist", path.display()));
    }
    let before = read(&path)?;
    let text = before.clone().unwrap_or_default();
    let place = block(&text).map_err(|e| format!("{}: {e}", o.file))?;
    if place.is_none() {
        let old = String::from_utf8_lossy(&text);
        let copy = |l: &str| l.starts_with("# Agent Operating Protocol") || l.starts_with("# AOP Constitution");
        if let Some(n) = old.lines().position(copy) {
            return Err(format!("{} line {}: an older copy without markers stands there; take it out by hand first", o.file, n + 1));
        }
    }
    // An update keeps the form of the first install.
    let was_everywhere = place.is_some_and(|(b, e)| !String::from_utf8_lossy(&text[b..e]).contains(MODULE_PATH));
    let core = if o.everywhere || was_everywhere {
        let dir = o.dir.to_str().ok_or("the path of the directory is not readable as text")?;
        CORE.replace(MODULE_PATH, &format!("`{dir}/aop/<name>.md`"))
    } else {
        CORE.to_string()
    };
    let after = match place {
        Some((b, e)) => [&text[..b], core.as_bytes(), &text[e..]].concat(),
        None if before.is_none() => core.clone().into_bytes(),
        None => [&text[..], b"\n", core.as_bytes()].concat(),
    };
    let mut changes = Vec::new();
    for (name, old) in modules(&o.dir)? {
        let new = MODULES.iter().find(|(m, _)| format!("{m}.md") == name).map_or(core.as_str(), |(_, t)| t);
        changes.push(Change { path: format!("aop/{name}"), before: old, after: Some(new.into()) });
    }
    changes.push(Change { path: o.file.clone(), before, after: Some(after) });
    Ok(changes)
}

fn remove(o: &Options) -> Result<Vec<Change>, String> {
    let before = read(&o.dir.join(&o.file))?;
    let text = before.clone().unwrap_or_default();
    let Some((b, e)) = block(&text).map_err(|e| format!("{}: {e}", o.file))? else {
        return Err(format!("{} holds no AOP text; name the right file with --file", o.file));
    };
    // The installer put one line end before the block; it goes too.
    let b = if b > 0 { b - 1 } else { 0 };
    let after = [&text[..b], &text[e..]].concat();
    let created = b == 0 && !text.starts_with(b"\n") && after.is_empty();
    let mut changes = vec![Change { path: o.file.clone(), before, after: (!created).then_some(after) }];
    for (name, old) in modules(&o.dir)? {
        changes.push(Change { path: format!("aop/{name}"), before: old, after: None });
    }
    Ok(changes)
}

/// The files of aop/ as they are. Refuses a directory of that name that is not ours.
fn modules(dir: &Path) -> Result<Vec<(String, Option<Vec<u8>>)>, String> {
    let home = dir.join("aop");
    let mut names: Vec<String> = MODULES.iter().map(|(m, _)| format!("{m}.md")).collect();
    names.push("AOP.md".into());
    match fs::symlink_metadata(&home) {
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => {}
        Err(e) => return Err(format!("{}: {e}", home.display())),
        Ok(m) if !m.is_dir() => return Err(format!("{} is a link or a file, not a directory of its own", home.display())),
        Ok(_) => {
            for entry in fs::read_dir(&home).map_err(|e| e.to_string())? {
                let name = entry.map_err(|e| e.to_string())?.file_name().to_string_lossy().into_owned();
                if !names.contains(&name) {
                    return Err(format!("aop/{name} is not part of the protocol; move it away first"));
                }
            }
        }
    }
    let mut found = Vec::new();
    for name in names {
        let old = read(&home.join(&name))?;
        if let Some(text) = &old {
            let first = String::from_utf8_lossy(text).lines().next().unwrap_or("").trim().to_string();
            let title = format!("# {}", name.trim_end_matches(".md"));
            let core = name == "AOP.md" && (first == BEGIN || first.starts_with("# Agent Operating Protocol") || first.starts_with("# AOP"));
            if first != title && !core {
                return Err(format!("aop/{name} is a file of your own; move it away first"));
            }
        }
        found.push((name, old));
    }
    Ok(found)
}

/// Reads the backup and turns it round. Refuses when a file was changed since.
fn undo(o: &Options) -> Result<Vec<Change>, String> {
    let home = o.dir.join(BACKUP);
    let list = read(&home.join("list"))?.ok_or("there is no install or remove to take back here")?;
    let mut changes = Vec::new();
    for (i, path) in String::from_utf8_lossy(&list).lines().enumerate() {
        let now = read(&o.dir.join(path))?;
        if now != read(&home.join(format!("{i}.after")))? {
            return Err(format!("{path} was changed since; use aop remove, which keeps your text"));
        }
        changes.push(Change { path: path.into(), before: now, after: read(&home.join(format!("{i}.before")))? });
    }
    changes.reverse();
    Ok(changes)
}

fn finish(o: &Options, changes: Vec<Change>) -> Result<String, String> {
    let changes: Vec<Change> = changes.into_iter().filter(|c| c.before != c.after).collect();
    if changes.is_empty() {
        return Ok(format!("AOP {VERSION} is there already. Nothing to change."));
    }
    let mut lines = vec![format!("{} {}", if o.dry_run { "Would change" } else { "Changed" }, o.dir.display())];
    for c in &changes {
        let word = match (&c.before, &c.after) {
            (None, _) => "create",
            (_, None) => "delete",
            _ => "change",
        };
        lines.push(format!("  {word} {}", c.path));
    }
    if o.dry_run {
        lines.push("Dry run: nothing was written.".into());
        return Ok(lines.join("\n"));
    }
    if o.command != "undo" {
        back_up(&o.dir, &changes)?;
    }
    for (i, c) in changes.iter().enumerate() {
        if let Err(e) = put(&o.dir.join(&c.path), c.after.as_deref()) {
            let mut text = format!("{}: {e}. ", c.path);
            let failed: Vec<&str> = changes[..=i].iter().rev()
                .filter(|c| {
                    let path = o.dir.join(&c.path);
                    let _ = put(&path, c.before.as_deref());
                    read(&path).ok() != Some(c.before.clone()) // what counts is the content, not the attempt
                })
                .map(|c| c.path.as_str()).collect();
            let _ = fs::remove_dir(o.dir.join("aop"));
            text += &if failed.is_empty() {
                "Everything is as it was before.".to_string()
            } else {
                format!("Could not put back {}; the old files are in {BACKUP}.", failed.join(", "))
            };
            return Err(text);
        }
    }
    let _ = fs::remove_dir(o.dir.join("aop")); // succeeds only when it is empty
    match o.command.as_str() {
        "undo" => {
            fs::remove_dir_all(o.dir.join(BACKUP)).map_err(|e| format!("{BACKUP}: {e}"))?;
        }
        "install" => {
            lines.push(format!("AOP {VERSION} is in {}. Add your profile below it. To take this back: aop undo", o.file));
            if o.file == "AGENTS.md" && o.dir.join("CLAUDE.md").exists() {
                lines.push("There is a CLAUDE.md too. If your tool reads that file, add this line to it: @AGENTS.md".into());
            }
        }
        _ => lines.push("Your own text stays, also your profile. To take this back: aop undo".into()),
    }
    Ok(lines.join("\n"))
}

/// Writes or deletes one file. Writing goes through a link and keeps the rights of the file.
fn put(path: &Path, text: Option<&[u8]>) -> std::io::Result<()> {
    match text {
        Some(t) => {
            if let Some(p) = path.parent() {
                fs::create_dir_all(p)?;
            }
            fs::write(path, t)
        }
        None if path.exists() => fs::remove_file(path),
        None => Ok(()),
    }
}

/// Keeps every file before and after the change. The list is written last: without it the backup does not count.
fn back_up(dir: &Path, changes: &[Change]) -> Result<(), String> {
    let home = dir.join(BACKUP);
    let fault = |e: std::io::Error| format!("no backup, so nothing was changed: {e}");
    if home.exists() {
        if !home.join("list").exists() && fs::read_dir(&home).map_err(fault)?.next().is_some() {
            return Err(format!("{BACKUP} holds something else; move it away first"));
        }
        fs::remove_dir_all(&home).map_err(fault)?;
    }
    put(&home.join(".gitignore"), Some(b"*\n")).map_err(fault)?;
    for (i, c) in changes.iter().enumerate() {
        put(&home.join(format!("{i}.before")), c.before.as_deref()).map_err(fault)?;
        put(&home.join(format!("{i}.after")), c.after.as_deref()).map_err(fault)?;
    }
    let list: Vec<&str> = changes.iter().map(|c| c.path.as_str()).collect();
    put(&home.join("list"), Some(list.join("\n").as_bytes())).map_err(fault)
}

fn status(o: &Options) -> Result<String, String> {
    let text = read(&o.dir.join(&o.file))?.unwrap_or_default();
    let Some((b, e)) = block(&text).map_err(|e| format!("{}: {e}", o.file))? else {
        return Err(format!("{} holds no AOP text", o.file));
    };
    let there = String::from_utf8_lossy(&text[b..e]).into_owned();
    let found = there.lines().find_map(|l| l.strip_prefix("# Agent Operating Protocol ")).unwrap_or("unknown").to_string();
    let open = install(o)?.iter().filter(|c| c.before != c.after).count();
    Ok(match open {
        0 => format!("AOP {found}, the same as this program."),
        n => format!("AOP {found}; this program holds {VERSION}. {n} files differ: aop install brings them up to date."),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicUsize, Ordering};

    static COUNT: AtomicUsize = AtomicUsize::new(0);

    fn place() -> PathBuf {
        let n = COUNT.fetch_add(1, Ordering::SeqCst);
        let dir = env::temp_dir().join(format!("aop-test-{}-{n}", std::process::id()));
        fs::create_dir_all(&dir).unwrap();
        dir.canonicalize().unwrap()
    }

    fn aop(dir: &Path, words: &[&str]) -> Result<String, String> {
        let mut args: Vec<String> = words.iter().map(|s| s.to_string()).collect();
        args.insert(1, dir.to_str().unwrap().into());
        run(&args)
    }

    /// Every file below a directory with its content, without the backup.
    fn all(dir: &Path) -> Vec<(String, Vec<u8>)> {
        let mut found = Vec::new();
        for entry in fs::read_dir(dir).unwrap().map(|e| e.unwrap().path()) {
            let name = entry.strip_prefix(dir).unwrap().display().to_string();
            if entry.is_dir() {
                if name != BACKUP {
                    found.push((format!("{name}/"), Vec::new()));
                    found.extend(all(&entry).into_iter().map(|(n, t)| (format!("{name}/{n}"), t)));
                }
            } else {
                found.push((name, fs::read(&entry).unwrap()));
            }
        }
        found.sort();
        found
    }

    const TEXTS: [&[u8]; 6] = [b"", b"\n", b"# Ours\nno last line end", b"# Ours\n", b"# Ours\r\nwindows\r\n", b"\xff\xfe not text\n"];

    #[test]
    fn remove_and_undo_give_back_every_byte() {
        for way in ["remove", "undo"] {
            for text in TEXTS.iter().map(|t| Some(*t)).chain([None]) {
                let dir = place();
                if let Some(t) = text {
                    fs::write(dir.join("AGENTS.md"), t).unwrap();
                }
                let before = all(&dir);
                aop(&dir, &["install"]).unwrap();
                assert_ne!(all(&dir), before);
                aop(&dir, &[way]).unwrap();
                assert_eq!(all(&dir), before, "{way} after {text:?}");
            }
        }
    }

    #[test]
    fn a_dry_run_writes_nothing() {
        let dir = place();
        fs::write(dir.join("AGENTS.md"), "# Ours\n").unwrap();
        let before = all(&dir);
        assert!(aop(&dir, &["install", "--dry-run"]).unwrap().contains("nothing was written"));
        assert_eq!(all(&dir), before);
        assert!(!dir.join(BACKUP).exists());
        aop(&dir, &["install"]).unwrap();
        let installed = all(&dir);
        for command in ["remove", "undo"] {
            aop(&dir, &[command, "--dry-run"]).unwrap();
            assert_eq!(all(&dir), installed);
        }
    }

    #[test]
    fn an_update_keeps_what_stands_around_the_block() {
        let dir = place();
        fs::write(dir.join("AGENTS.md"), "# Ours\n").unwrap();
        aop(&dir, &["install"]).unwrap();
        let file = dir.join("AGENTS.md");
        let old = fs::read_to_string(&file).unwrap().replace("Finish the task.", "An older rule.") + "\n## Our profile\n";
        fs::write(&file, old).unwrap();
        assert!(aop(&dir, &["status"]).unwrap().contains("1 files differ"));
        aop(&dir, &["install"]).unwrap();
        let new = fs::read_to_string(&file).unwrap();
        assert_eq!(new, format!("# Ours\n\n{CORE}\n## Our profile\n"));
        assert!(aop(&dir, &["install"]).unwrap().contains("Nothing to change"));
        assert!(aop(&dir, &["status"]).unwrap().contains("the same"));
        aop(&dir, &["remove"]).unwrap();
        assert_eq!(fs::read_to_string(&file).unwrap(), "# Ours\n\n## Our profile\n");
        assert!(!dir.join("aop").exists());
    }

    #[test]
    fn everywhere_names_the_full_path_and_an_update_keeps_it() {
        let dir = place();
        aop(&dir, &["install", "--everywhere", "--file", "CLAUDE.md"]).unwrap();
        let full = format!("`{}/aop/<name>.md`", dir.display());
        assert!(fs::read_to_string(dir.join("CLAUDE.md")).unwrap().contains(&full));
        assert!(aop(&dir, &["install", "--file", "CLAUDE.md"]).unwrap().contains("Nothing to change"));
        assert!(!dir.join("AGENTS.md").exists());
    }

    #[test]
    fn it_refuses_what_it_does_not_understand() {
        let cases: [(&str, &str, &str); 7] = [
            ("AGENTS.md", "<!-- aop:begin -->\ntext\n", "once each"),
            ("AGENTS.md", "<!-- aop:end -->\n<!-- aop:begin -->\n", "once each"),
            ("AGENTS.md", "<!-- aop:begin -->\n<!-- aop:end -->\n<!-- aop:begin -->\n<!-- aop:end -->\n", "once each"),
            ("AGENTS.md", "text\n# Agent Operating Protocol 0.3.0\n", "line 2"),
            ("aop/notes.md", "mine", "not part of the protocol"),
            ("aop/code.md", "mine", "a file of your own"),
            (".aop-backup/mine", "mine", "something else"),
        ];
        for (name, text, want) in cases {
            let dir = place();
            put(&dir.join(name), Some(text.as_bytes())).unwrap();
            let before = all(&dir);
            let fault = aop(&dir, &["install"]).unwrap_err();
            assert!(fault.contains(want), "{name}: {fault}");
            assert_eq!(all(&dir), before);
        }
        let dir = place();
        assert!(aop(&dir, &["remove"]).unwrap_err().contains("no AOP text"));
        assert!(aop(&dir, &["undo"]).unwrap_err().contains("no install"));
        assert!(aop(&dir, &["install", "--file", "../x.md"]).unwrap_err().contains("inside"));
        assert!(aop(&dir, &["install", "--fiel"]).unwrap_err().contains("unknown option"));
    }

    #[test]
    fn a_marker_inside_a_sentence_does_not_count() {
        let text = b"Between <!-- aop:begin --> and <!-- aop:end --> stands the text.\n";
        assert_eq!(block(text), Ok(None));
    }

    #[test]
    fn undo_refuses_when_the_text_was_changed_since() {
        let dir = place();
        aop(&dir, &["install"]).unwrap();
        fs::write(dir.join("AGENTS.md"), format!("{CORE}\n## Our profile\n")).unwrap();
        assert!(aop(&dir, &["undo"]).unwrap_err().contains("use aop remove"));
    }

    #[test]
    fn a_failed_write_puts_everything_back() {
        let dir = place();
        fs::write(dir.join("AGENTS.md"), "# Ours\n").unwrap();
        let before = all(&dir);
        let mut rights = fs::metadata(dir.join("AGENTS.md")).unwrap().permissions();
        rights.set_readonly(true);
        fs::set_permissions(dir.join("AGENTS.md"), rights).unwrap();
        if fs::write(dir.join("AGENTS.md"), "# Ours\n").is_ok() {
            return; // the account may write everywhere, so the fault cannot be made here
        }
        assert!(aop(&dir, &["install"]).unwrap_err().contains("as it was before"));
        assert_eq!(all(&dir), before);
    }

    #[cfg(unix)]
    #[test]
    fn it_writes_through_a_link_and_refuses_one_that_leads_nowhere() {
        let dir = place();
        fs::write(dir.join("real.md"), "# Ours\n").unwrap();
        std::os::unix::fs::symlink("real.md", dir.join("AGENTS.md")).unwrap();
        aop(&dir, &["install"]).unwrap();
        assert!(fs::read_to_string(dir.join("real.md")).unwrap().contains(BEGIN));
        assert!(fs::symlink_metadata(dir.join("AGENTS.md")).unwrap().is_symlink());
        aop(&dir, &["remove"]).unwrap();
        assert_eq!(fs::read_to_string(dir.join("real.md")).unwrap(), "# Ours\n");
        let dir = place();
        std::os::unix::fs::symlink("nowhere.md", dir.join("AGENTS.md")).unwrap();
        assert!(aop(&dir, &["install"]).is_err());
    }

    #[test]
    fn the_program_holds_every_module_and_one_version() {
        assert!(CORE.contains(&format!("# Agent Operating Protocol {VERSION}\n")));
        assert_eq!(CORE.matches(MODULE_PATH).count(), 1);
        let files = fs::read_dir(concat!(env!("CARGO_MANIFEST_DIR"), "/../aop")).unwrap().count();
        assert_eq!(files, MODULES.len() + 1);
    }
}
