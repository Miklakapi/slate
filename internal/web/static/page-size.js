import { columnsIn } from './column-grid.js'

// Rough sizes in pixels, a page does not have to fill the window exactly.
const card = 52 // With a title of two lines and the gap below it.
const aroundCards = 140 // The header and the pages.
const besideCards = 224 // The list of spaces.
const widest = 1500

// How many to-dos of the archive fill the window, never fewer than a small screen gets.
export function fittingPageSize() {
    const columns = columnsIn(Math.min(window.innerWidth - besideCards, widest))
    const rows = Math.floor((window.innerHeight - aroundCards) / card)
    return Math.max(30, columns * rows)
}
