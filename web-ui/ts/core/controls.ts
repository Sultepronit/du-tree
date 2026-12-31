import { doFetch } from "../api/fetch"
import excluded from "./exclude"

import type { DataBranch, DataNode, Queue, QueueBranch, ReqOptions, Report } from "../types"
import { getFiltersEtc } from "./filters"
import { disablePathInput, enablePathInput, handlePathInput } from "./pathInput"
import {
    createBranch,
    buildTree,
    updateTree,
    simulateScan,
    resetTree,
    updateBranch
} from "./treeBuilder"

import { setOptions as setTemplateOptions } from "./treeTemplates"

const optionsForm = document.getElementById("options") as HTMLFormElement
const scanButton = document.getElementById("scan") as HTMLButtonElement
const autoExit = document.getElementById("auto-exit") as HTMLInputElement
const treeRoot = document.getElementById("tree-root") as HTMLElement

export { autoExit }

const baceLimit = 50
let rootPath = ""

// page close
window.addEventListener("pagehide", () => {
    if (autoExit.checked) {
        navigator.sendBeacon("/exit")
    }
})

export function setOptions(inputOptions: ReqOptions) {
    setTemplateOptions(inputOptions)
    optionsForm["size-type"].value = inputOptions.blockSize ? "block" : "apparent"
    optionsForm["one-fs"].checked = inputOptions.oneFS
    optionsForm["count-links"].checked = inputOptions.countLinks

    if (
        inputOptions.excludeHidden ||
        (inputOptions.exPatt?.length > 0 && inputOptions.exPatt[0] !== "")
    ) {
        optionsForm.exclude.checked = true
        excluded.show(true)
        excluded.set({
            hidden: inputOptions.excludeHidden,
            patterns: inputOptions.exPatt
        })
    }
}

optionsForm.exclude.addEventListener("change", e => {
    excluded.show(e.target.checked)
})

function disableEdit() {
    optionsForm.scanset.disabled = true
    disablePathInput()
    excluded.disable()
}

function enableEdit() {
    optionsForm.scanset.disabled = false
    enablePathInput()
    excluded.enable()
    resetTree()
}

// is there need for "blank"?
type statusType = "blank" | "setting" | "ready" | "scanning" | "done"
const status = {
    _val: "blank",
    get(): statusType {
        return this._val
    },
    set(newVal: statusType) {
        // console.log(this._val, newVal)
        this._val = newVal
        if (newVal === "setting") {
            scanButton.disabled = true
            scanButton.title = ""
        } else if (newVal === "ready") {
            removeCanceled()
            enableEdit()
            scanButton.disabled = false
            scanButton.title = "Scan\t[Enter]"
        } else if (newVal === "scanning") {
            disableEdit()
            simulateScan()
            scanButton.disabled = true
            scanButton.title = ""
        } else if (newVal === "done") {
            scanButton.disabled = false
            scanButton.title = "Discard results & set new scan\t[Ctrl+Enter]"
        }
    }
}
export { status }
document.addEventListener("path-status", (e: CustomEvent) => {
    status.set(e.detail === "valid" ? "ready" : "setting")
})

function getOptions() {
    const options = {
        blockSize: optionsForm["size-type"].value === "block",
        oneFS: optionsForm["one-fs"].checked,
        countLinks: optionsForm["count-links"].checked
    } as ReqOptions

    if (optionsForm.exclude.checked === true) {
        const exc = excluded.get()
        options.excludeHidden = exc.hidden
        options.exPatt = exc.patterns as string[]
    }

    return options
}

export async function initTree(path: string, initScan = true) {
    rootPath = path
    status.set("scanning")

    const options = getOptions()
    setTemplateOptions(options)

    let data: Report
    if (initScan) {
        data = await doFetch("/scan", {
            path,
            limit: baceLimit,
            options,
            filters: getFiltersEtc()
        })
    } else {
        data = await doFetch("/update", {
            filters: getFiltersEtc(),
            queue: {
                newBranch: true,
                branches: [{ id: 0, limit: baceLimit }],
                nodes: [0]
            } as Queue
        })
    }

    console.log(data)
    if (!data) {
        // one of cases -- dir without the access
        status.set("done")
        return
    }

    buildTree(data, path)
    // if (data.temp) initUpdates()
    // if (data?.branches[0].temp) initUpdates()
    // if (false) initUpdates()
    // else status.set("done")
    // update(data)
    // prepareQueue(data)
    initUpdates(data)
}
document.addEventListener("scan-request", (e: CustomEvent) => {
    initTree(e.detail)
})

scanButton.addEventListener("click", () => {
    const st = status.get()
    if (st === "ready") {
        initTree(rootPath)
    } else if (st === "done") {
        status.set("ready")
    }
})

function rescan() {
    removeCanceled()
    resetTree()
    simulateScan()
    initTree(rootPath)
}
document.getElementById("rescan-button").addEventListener("click", rescan)

let canceled = false
export function setCanceled() {
    canceled = true
    document.body.classList.add("canceled")
    treeRoot.classList.remove("temp")
}

export function removeCanceled() {
    if (!canceled) return
    canceled = false
    document.body.classList.remove("canceled")
}

let interval = 200
async function cancel() {
    interval = 100
    setCanceled()
    const re = await doFetch("/cancel")
    console.log(re)
    // if (re?.status === "canceled") setCanceled()
    if (re?.status !== "canceled") removeCanceled()
}
document.getElementById("cancel").addEventListener("click", cancel)

// let updateList = [] as { path: string; limit: number }[]
let updateFilterList = [] as { path: string; limit: number }[]

const updateQueue = { branches: [], nodes: [] } as Queue
// const updateQueue = null as Queue

function prepareQueue(data: Report) {
    const branchesQueue = [] as QueueBranch[]
    for (const b of data.branches) {
        if (b.temp) branchesQueue.push({ id: b.id, limit: b.limit })
    }
    if (branchesQueue.length < 1) {
        status.set("done")
        return
    }

    updateQueue.branches = branchesQueue

    updateQueue.nodes.length = 0
    for (const d of data.dirs) {
        if (d.temp) updateQueue.nodes.push(d.id)
    }

    update()
}

async function update() {
    await new Promise(resolve => setTimeout(resolve, interval))
    if (interval < 900) interval += 100

    const data = await doFetch("/update", {
        filters: getFiltersEtc(),
        // list: updateList
        queue: updateQueue
    })

    // console.log(updates)
    if (!data) {
        status.set("done")
        setCanceled()
        return
    }

    updateTree(data)
    // sanitizeUpdateList(updates)

    // if (!updates[0].temp) {
    //     // syncing = false
    //     status.set("done")
    //     return
    // }

    // update()
    prepareQueue(data)
}

function initUpdates(data: Report) {
    // console.log('init?')
    // updateList = [{ path: "", limit: baceLimit }]
    // updateQueue.branches = []
    // updateQueue.nodes = []
    // updateFilterList = []
    interval = 200
    // update()
    prepareQueue(data)
}

async function filterUpdate() {
    for (const req of updateFilterList) {
        const data = (await doFetch("/dir", { ...req, filters: getFiltersEtc() })) as DataNode
        // console.log(data)
        data.name = req.path
        updateBranch(data)
    }
}

document.addEventListener("filter-update", filterUpdate)
document.addEventListener("sorting-update", filterUpdate)

// function populateUpdateList(data: DataBranch, prePath: string, dirname: string) {
//     const path = prePath ? `${prePath}/${dirname}` : dirname
//     if (status.get() === "scanning" && data.temp) {
//         updateList.push({ path, limit: baceLimit })
//     }
//     if (data.isFiltered) {
//         updateFilterList.push({ path, limit: baceLimit })
//     }
// }

// function sanitizeUpdateList(results: DataNode[]) {
//     updateList = updateList.filter((_, i) => !results[i] || results[i].temp)
// }

async function addMore(button: HTMLButtonElement) {
    // const path = rootPath + button.dataset.path
    const path = button.dataset.path
    // const path = dataset.path ? `${dataset.path}/${dataset.name}` : dataset.name
    console.log(button.dataset.path)
    const limit = Number(button.dataset.limit) * 2
    // console.log(path)
    const data = (await doFetch("/dir", { path, limit, filters: getFiltersEtc() })) as DataNode
    // console.log(data)

    button.dataset.limit = limit.toString()
    // appendBranch(data, button, limit)

    data.name = button.dataset.path
    updateBranch(data)

    // const branch = updateList.find(b => b.path === button.dataset.path)
    // if (branch) branch.limit = limit
    const branch2 = updateFilterList.find(b => b.path === button.dataset.path)
    if (branch2) branch2.limit = limit
}

async function unfoldDir(target: HTMLElement) {
    const l = target.classList
    if (
        l.contains("itself") ||
        l.contains("link") ||
        l.contains("unavailable") ||
        l.contains("removed")
    )
        return

    const shoot = target.closest("div.shoot") as HTMLDivElement
    const dataset = shoot?.dataset

    if (!dataset.nested) {
        dataset.nested = "true"
        target.classList.add("pending", "unfold")

        const path = dataset.path ? `${dataset.path}/${dataset.name}` : dataset.name

        const data = (await doFetch("/dir", {
            path,
            limit: baceLimit,
            filters: getFiltersEtc()
        })) as DataBranch
        console.log("dir:", data)

        if (data.isRemoved) {
            console.log("here we go?")
            target.classList.remove("pending", "unfold")
            target.classList.add("removed")
            shoot.title += "\n\nNo directory found at this path!\n Rescan to update the tree."
            console.log(shoot.title)
            return
        }

        if (dataset.name !== data.name) {
            // orphans of reseted entry!
            return
        }

        // populateUpdateList(data, dataset.path, dataset.name)

        const branch = createBranch(data, dataset.path)
        // if (branch) shoot.appendChild(branch)
        if (branch) {
            if (!target.classList.contains("unfold")) {
                branch.querySelector(".dir-content").classList.add("hidden")
            }
            shoot.appendChild(branch)
        }
        target.classList.remove("pending")
    } else {
        target.classList.toggle("unfold")
        if (target.classList.contains("pending")) return

        // shoot.querySelector<HTMLDivElement>(".dir-content").hidden =
        //     !target.classList.contains("unfold")
        shoot.querySelector<HTMLDivElement>(".dir-content").classList.toggle("hidden")
    }
}

document.getElementById("tree").addEventListener("click", async e => {
    const target = e.target as HTMLDivElement | HTMLButtonElement
    // console.log(target)
    if (target instanceof HTMLButtonElement && target.name === "add-more") addMore(target)
    else if (target.classList.contains("td")) unfoldDir(target)
})

document.getElementById("use-animation").addEventListener("click", e => {
    // toggleCSS("./style/animations.css", "animations-css", (e.target as HTMLInputElement).checked)
    if ((e.target as HTMLInputElement).checked) {
        document.body.classList.add("animation")
    } else {
        document.body.classList.remove("animation")
    }
})

document.addEventListener("keydown", e => {
    // console.log(e.key)
    // console.log(e.code)
    if (e.ctrlKey && e.code === "KeyQ") {
        autoExit.checked = !autoExit.checked
    }

    const st = status.get()
    // if (st === "scanning") return
    if (st === "scanning") {
        if (e.key === "Escape") cancel()
    } else if (st === "done") {
        // if (e.key === "Enter" && e.ctrlKey) {
        //     e.preventDefault()
        //     status.set("ready")
        // }
        if (e.key === "Enter") {
            e.preventDefault()

            if (e.ctrlKey) {
                status.set("ready")
            } else if (e.shiftKey && canceled) {
                rescan()
            }
        }
    } else {
        handlePathInput(e)
    }
})
