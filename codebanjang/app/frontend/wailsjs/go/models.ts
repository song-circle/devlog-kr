export namespace claudecode {
	
	export class AuthStatus {
	    loggedIn: boolean;
	    authMethod: string;
	    email?: string;
	    orgName?: string;
	    plan?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loggedIn = source["loggedIn"];
	        this.authMethod = source["authMethod"];
	        this.email = source["email"];
	        this.orgName = source["orgName"];
	        this.plan = source["plan"];
	        this.error = source["error"];
	    }
	}

}

export namespace dbquery {
	
	export class Result {
	    columns: string[];
	    rows: any[][];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.truncated = source["truncated"];
	    }
	}

}

export namespace main {
	
	export class BoardItem {
	    id: string;
	    text: string;
	    who: string;
	    when: string;
	    costUsd: number;
	    reason: string;
	    local: boolean;
	    commit: string;
	    deployedBy: string;
	
	    static createFrom(source: any = {}) {
	        return new BoardItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.who = source["who"];
	        this.when = source["when"];
	        this.costUsd = source["costUsd"];
	        this.reason = source["reason"];
	        this.local = source["local"];
	        this.commit = source["commit"];
	        this.deployedBy = source["deployedBy"];
	    }
	}
	export class Column {
	    key: string;
	    title: string;
	    hint: string;
	    items: BoardItem[];
	
	    static createFrom(source: any = {}) {
	        return new Column(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.title = source["title"];
	        this.hint = source["hint"];
	        this.items = this.convertValues(source["items"], BoardItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConfigGuess {
	    dsn: string;
	    viaSSH: boolean;
	    aesKey: string;
	    sshAddr: string;
	    sshUser: string;
	    sshPassword: string;
	    sshKey: string;
	    from: string[];
	
	    static createFrom(source: any = {}) {
	        return new ConfigGuess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dsn = source["dsn"];
	        this.viaSSH = source["viaSSH"];
	        this.aesKey = source["aesKey"];
	        this.sshAddr = source["sshAddr"];
	        this.sshUser = source["sshUser"];
	        this.sshPassword = source["sshPassword"];
	        this.sshKey = source["sshKey"];
	        this.from = source["from"];
	    }
	}
	export class DataAnswer {
	    note: string;
	    sql: string;
	    result?: dbquery.Result;
	    error: string;
	    costUsd: number;
	
	    static createFrom(source: any = {}) {
	        return new DataAnswer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.note = source["note"];
	        this.sql = source["sql"];
	        this.result = this.convertValues(source["result"], dbquery.Result);
	        this.error = source["error"];
	        this.costUsd = source["costUsd"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Detail {
	    request: store.RequestRow;
	    tasks: store.TaskRow[];
	    checks: store.CheckRow[];
	    report: string;
	    diff: string;
	    answer: string;
	    messages: store.Message[];
	    deployTarget: string;
	    lastAnswer: string;
	    protect: string[];
	    plainSummary: string;
	
	    static createFrom(source: any = {}) {
	        return new Detail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request = this.convertValues(source["request"], store.RequestRow);
	        this.tasks = this.convertValues(source["tasks"], store.TaskRow);
	        this.checks = this.convertValues(source["checks"], store.CheckRow);
	        this.report = source["report"];
	        this.diff = source["diff"];
	        this.answer = source["answer"];
	        this.messages = this.convertValues(source["messages"], store.Message);
	        this.deployTarget = source["deployTarget"];
	        this.lastAnswer = source["lastAnswer"];
	        this.protect = source["protect"];
	        this.plainSummary = source["plainSummary"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EasyConfig {
	    enabled: boolean;
	    askId: number;
	    codeMode: string;
	    team: Record<string, number>;
	    budgetUsd: number;
	    fixRounds: number;
	    locked: boolean;
	    viewOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EasyConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.askId = source["askId"];
	        this.codeMode = source["codeMode"];
	        this.team = source["team"];
	        this.budgetUsd = source["budgetUsd"];
	        this.fixRounds = source["fixRounds"];
	        this.locked = source["locked"];
	        this.viewOnly = source["viewOnly"];
	    }
	}
	export class EasyStartInput {
	    projectId: number;
	    request: string;
	    kind: string;
	
	    static createFrom(source: any = {}) {
	        return new EasyStartInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.request = source["request"];
	        this.kind = source["kind"];
	    }
	}
	export class EmployeeView {
	    id: number;
	    name: string;
	    role: string;
	    model: string;
	    prompt: string;
	    connection: string;
	    authMode: string;
	    createdAt: string;
	    status: claudecode.AuthStatus;
	    loggingIn: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EmployeeView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.model = source["model"];
	        this.prompt = source["prompt"];
	        this.connection = source["connection"];
	        this.authMode = source["authMode"];
	        this.createdAt = source["createdAt"];
	        this.status = this.convertValues(source["status"], claudecode.AuthStatus);
	        this.loggingIn = source["loggingIn"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FollowUpInput {
	    id: string;
	    answer: string;
	    allowProtected: boolean;
	    budgetUsd: number;
	
	    static createFrom(source: any = {}) {
	        return new FollowUpInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.answer = source["answer"];
	        this.allowProtected = source["allowProtected"];
	        this.budgetUsd = source["budgetUsd"];
	    }
	}
	export class KnowledgeView {
	    projectId: number;
	    text: string;
	    path: string;
	    exists: boolean;
	    git: string;
	    chars: number;
	    capped: boolean;
	
	    static createFrom(source: any = {}) {
	        return new KnowledgeView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.text = source["text"];
	        this.path = source["path"];
	        this.exists = source["exists"];
	        this.git = source["git"];
	        this.chars = source["chars"];
	        this.capped = source["capped"];
	    }
	}
	export class LogInput {
	    addr: string;
	    user: string;
	    key: string;
	    password: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new LogInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.addr = source["addr"];
	        this.user = source["user"];
	        this.key = source["key"];
	        this.password = source["password"];
	        this.path = source["path"];
	    }
	}
	export class Overview {
	    projectId: number;
	    remote: boolean;
	    dev: string;
	    prod: string;
	    fetchErr: string;
	    me: string;
	    prodTime: string;
	    devAhead: number;
	    localBranch: string;
	    localDirty: number;
	    localBehind: number;
	    localAhead: number;
	    columns: Column[];
	    commits: workspace.Commit[];
	    commitRequest: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.remote = source["remote"];
	        this.dev = source["dev"];
	        this.prod = source["prod"];
	        this.fetchErr = source["fetchErr"];
	        this.me = source["me"];
	        this.prodTime = source["prodTime"];
	        this.devAhead = source["devAhead"];
	        this.localBranch = source["localBranch"];
	        this.localDirty = source["localDirty"];
	        this.localBehind = source["localBehind"];
	        this.localAhead = source["localAhead"];
	        this.columns = this.convertValues(source["columns"], Column);
	        this.commits = this.convertValues(source["commits"], workspace.Commit);
	        this.commitRequest = source["commitRequest"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReleaseResult {
	    url: string;
	    created: boolean;
	    changes: string[];
	
	    static createFrom(source: any = {}) {
	        return new ReleaseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.created = source["created"];
	        this.changes = source["changes"];
	    }
	}
	export class StartInput {
	    projectId: number;
	    request: string;
	    mode: string;
	    team: Record<string, number>;
	    panels: Record<string, Array<number>>;
	    rounds: number;
	    budgetUsd: number;
	    fixRounds: number;
	    plain: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StartInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.request = source["request"];
	        this.mode = source["mode"];
	        this.team = source["team"];
	        this.panels = source["panels"];
	        this.rounds = source["rounds"];
	        this.budgetUsd = source["budgetUsd"];
	        this.fixRounds = source["fixRounds"];
	        this.plain = source["plain"];
	    }
	}

}

export namespace ollama {
	
	export class Model {
	    name: string;
	    sizeGb: number;
	    family: string;
	    params: string;
	    quant: string;
	
	    static createFrom(source: any = {}) {
	        return new Model(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.sizeGb = source["sizeGb"];
	        this.family = source["family"];
	        this.params = source["params"];
	        this.quant = source["quant"];
	    }
	}
	export class ProbeResult {
	    model: string;
	    toolCalls: number;
	    readFile: boolean;
	    json: boolean;
	    seconds: number;
	    note?: string;
	    at: string;
	
	    static createFrom(source: any = {}) {
	        return new ProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = source["model"];
	        this.toolCalls = source["toolCalls"];
	        this.readFile = source["readFile"];
	        this.json = source["json"];
	        this.seconds = source["seconds"];
	        this.note = source["note"];
	        this.at = source["at"];
	    }
	}
	export class Status {
	    running: boolean;
	    version: string;
	    models: Model[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.version = source["version"];
	        this.models = this.convertValues(source["models"], Model);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace store {
	
	export class CheckRow {
	    round: number;
	    command: string;
	    exitCode: number;
	    timedOut: boolean;
	    seconds: number;
	    protected: string;
	    logPath: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.round = source["round"];
	        this.command = source["command"];
	        this.exitCode = source["exitCode"];
	        this.timedOut = source["timedOut"];
	        this.seconds = source["seconds"];
	        this.protected = source["protected"];
	        this.logPath = source["logPath"];
	    }
	}
	export class Employee {
	    id: number;
	    name: string;
	    role: string;
	    model: string;
	    prompt: string;
	    connection: string;
	    authMode: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Employee(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.model = source["model"];
	        this.prompt = source["prompt"];
	        this.connection = source["connection"];
	        this.authMode = source["authMode"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Message {
	    id: number;
	    requestId: string;
	    taskId: number;
	    meeting: string;
	    round: number;
	    sender: string;
	    receiver: string;
	    kind: string;
	    content: string;
	    data: string;
	    costUsd: number;
	    at: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.requestId = source["requestId"];
	        this.taskId = source["taskId"];
	        this.meeting = source["meeting"];
	        this.round = source["round"];
	        this.sender = source["sender"];
	        this.receiver = source["receiver"];
	        this.kind = source["kind"];
	        this.content = source["content"];
	        this.data = source["data"];
	        this.costUsd = source["costUsd"];
	        this.at = source["at"];
	    }
	}
	export class Project {
	    id: number;
	    name: string;
	    repo: string;
	    checks: string[];
	    protect: string[];
	    notes: string;
	    copyFiles: string[];
	    setup: string[];
	    secrets: string[];
	    devBranch: string;
	    prodBranch: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.repo = source["repo"];
	        this.checks = source["checks"];
	        this.protect = source["protect"];
	        this.notes = source["notes"];
	        this.copyFiles = source["copyFiles"];
	        this.setup = source["setup"];
	        this.secrets = source["secrets"];
	        this.devBranch = source["devBranch"];
	        this.prodBranch = source["prodBranch"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class RequestRow {
	    id: string;
	    text: string;
	    repo: string;
	    worktree: string;
	    branch: string;
	    base: string;
	    status: string;
	    reason: string;
	    plan: string;
	    config: string;
	    createdAt: string;
	    finishedAt: string;
	    costUsd: number;
	    runs: number;
	    mode: string;
	    projectId: number;
	    project: string;
	
	    static createFrom(source: any = {}) {
	        return new RequestRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.repo = source["repo"];
	        this.worktree = source["worktree"];
	        this.branch = source["branch"];
	        this.base = source["base"];
	        this.status = source["status"];
	        this.reason = source["reason"];
	        this.plan = source["plan"];
	        this.config = source["config"];
	        this.createdAt = source["createdAt"];
	        this.finishedAt = source["finishedAt"];
	        this.costUsd = source["costUsd"];
	        this.runs = source["runs"];
	        this.mode = source["mode"];
	        this.projectId = source["projectId"];
	        this.project = source["project"];
	    }
	}
	export class RuleCandidate {
	    id: number;
	    projectId: number;
	    requestId: string;
	    rule: string;
	    why: string;
	    status: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.requestId = source["requestId"];
	        this.rule = source["rule"];
	        this.why = source["why"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class TaskRow {
	    id: number;
	    seq: number;
	    kind: string;
	    role: string;
	    title: string;
	    status: string;
	    result: string;
	    instructions: string;
	    costUsd: number;
	    seconds: number;
	    estimated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TaskRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.seq = source["seq"];
	        this.kind = source["kind"];
	        this.role = source["role"];
	        this.title = source["title"];
	        this.status = source["status"];
	        this.result = source["result"];
	        this.instructions = source["instructions"];
	        this.costUsd = source["costUsd"];
	        this.seconds = source["seconds"];
	        this.estimated = source["estimated"];
	    }
	}
	export class Workspace {
	    id: number;
	    name: string;
	    projectIds: number[];
	    projects: Project[];
	    openedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Workspace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.projectIds = source["projectIds"];
	        this.projects = this.convertValues(source["projects"], Project);
	        this.openedAt = source["openedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace workspace {
	
	export class Commit {
	    hash: string;
	    parents: string[];
	    subject: string;
	    author: string;
	    date: string;
	    refs: string[];
	
	    static createFrom(source: any = {}) {
	        return new Commit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.parents = source["parents"];
	        this.subject = source["subject"];
	        this.author = source["author"];
	        this.date = source["date"];
	        this.refs = source["refs"];
	    }
	}

}

