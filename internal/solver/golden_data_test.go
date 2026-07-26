package solver

// goldenInput is the fixed 125-number starting cube used by the regression
// tests. Steepest ascent is fully deterministic, so any run over this input
// must reproduce byte-identical logs.
var goldenInput = []int{105, 60, 71, 25, 86, 19, 119, 11, 78, 108, 35, 89, 65, 58, 41, 114, 59, 95, 33, 97, 49, 76, 61, 96, 73, 111, 37, 79, 32, 122, 8, 64, 42, 10, 5, 3, 43, 94, 72, 26, 44, 124, 13, 53, 6, 100, 22, 15, 57, 87, 20, 82, 31, 63, 45, 70, 38, 99, 47, 115, 85, 1, 23, 67, 121, 56, 18, 74, 123, 29, 12, 102, 16, 2, 125, 107, 40, 120, 113, 117, 17, 27, 54, 110, 28, 81, 50, 109, 46, 14, 90, 92, 51, 4, 24, 75, 77, 69, 68, 84, 88, 103, 80, 66, 39, 7, 118, 30, 34, 106, 83, 55, 98, 9, 104, 21, 91, 36, 93, 116, 48, 101, 112, 52, 62}
