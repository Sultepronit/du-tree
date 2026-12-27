import type { DataNode } from "../types"

export function sortBySizeThanName(list: DataNode[], asc: boolean) {
    const dirFactor = asc ? -1 : 1
    return list.sort((a, b) => {
        if (b.size === a.size) {
            return a.name.localeCompare(b.name)
        }
        return (b.size - a.size) * dirFactor
    })
}

export function sortByModTimeThanName(list: DataNode[], asc: boolean) {
    const dirFactor = asc ? 1 : -1
    return list.sort((a, b) => {
        if (b.modTime === a.modTime) {
            return a.name.localeCompare(b.name)
        }
        return (a.modTime - b.modTime) * dirFactor
    })
}

export function sortByName(list: DataNode[], asc: boolean) {
    const dirFactor = asc ? 1 : -1
    return list.sort((a, b) => a.name.localeCompare(b.name) * dirFactor)
}
