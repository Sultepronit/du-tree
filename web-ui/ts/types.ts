export type SystemContext = {
    isRoot: boolean
    user?: string
    host?: string
}

export type PathSugg = {
    name: string
    link?: string
    isLocked?: true
    isEmpty?: true
}
export type PathDetails = {
    inputPath: string
    workingPath?: string
    replacement?: [string, string]
    nextDirs?: PathSugg[]
    isLocked?: true
    isRemoved?: true
}

export type ReqOptions = {
    blockSize?: boolean
    oneFS?: boolean
    countLinks?: boolean
    excludeHidden?: boolean
    exPatt?: string[]
}

export type DataNode = {
    name: string
    type: string
    size: number
    modTime: number
    scanTime: number
    temp?: number
    locked?: number
    linkPath?: string
    nlink?: number
    isNeglected?: true
    content?: DataNode[]
}

export type DataBranch = {
    name?: string
    size?: number
    temp?: number
    locked?: number
    isRemoved?: true
    content?: DataNode[]
    contentCount?: number
    isFiltered?: true
    hiddenItems?: number
    hiddenSize?: number
}

export type ViewNode = {
    data: DataNode
    shoot?: HTMLDivElement
    sizeVidget?: HTMLDivElement
    nameVidget?: HTMLDivElement
}

export type ViewBranch = {
    size: number
    data: DataNode[]
    // isFull?: true // need?
    filtered?: DataNode[] // needs to be persistent?
    hiddenItems?: number
    hiddenSize?: number
    // limit?: number
    viewNodesIndex: Map<string, ViewNode>
    store: DocumentFragment
    hiddenSummary?: ViewNode
    ul?: HTMLUListElement
}

// new!

export type CacheBranch = {
    id: number
    size: number
    content: (DirNode | FileNode)[]
    hiddenItems?: number
    hiddenSize?: number
}

export type DirNode = {
    id: number
    name: string
    size: number
    modTime: number
    scanTime: number
    locked?: number
    isEmpty?: true
    temp?: number
    notFound?: true

    // to shut up TS!
    type?: string
    nlink?: number
    isNeglected?: boolean
}

export type FileNode = {
    id: number
    name: string
    type: string
    size: number
    modTime: number
    scanTime: number
    linkPath: string
    nlink: number
    isNeglected: boolean

    // to shut up TS!
    locked?: number
    temp?: number
}

export type DataBranch2 = {
    id: number
    temp?: number
    childrenCount: number
    childrenIds?: number[]
    limit: number
    isFiltered?: true
    hiddenChildren?: number
    hiddenSize?: number
}

export type QueueBranch = {
    id: number
    limit: number
}

export type Queue = {
    newBranch?: true
    branches: QueueBranch[]
    nodes: number[]
}

export type Report = {
    branches?: DataBranch2[]
    dirs?: DirNode[]
    files?: FileNode[]
}
