package solver

import (
	"fmt"
)

func printOutput(cube Cube) {
	n := 5
	// fmt.Println()
	// fmt.Println(cube_shift_y(cube))
	// fmt.Println()
	// fmt.Println(cube_shift_x(cube))
	// fmt.Println()
    // Print cube faces for z=1 to z=n (original)
	
    fmt.Println("5 faces for z=1 until z=5 (original - top to bottom view):")
    for k := 0; k < n; k++ {
        fmt.Printf("Face for z=%d:\n", k+1)
        for j := 0; j < n; j++ {
            fmt.Println(cube[k][j])
        }
        fmt.Println()
    }

    // Print cube faces for z=1 to z=n (rotation around y-axis)
    fmt.Println("5 faces for z=1 until z=5 (rotation around y-axis):")
    rotatedY := cube_shift_y(cube)
    for k := 0; k < n; k++ {
        fmt.Printf("Face for z=%d:\n", k+1)
        for j := 0; j < n; j++ {
            fmt.Println(rotatedY[k][j])
        }
        fmt.Println()
    }

    // Print cube faces for z=1 to z=n (rotation around x-axis)
    fmt.Println("5 faces for z=1 until z=5 (rotation around x-axis):")
    rotatedX := cube_shift_x(cube)
    for k := 0; k < n; k++ {
        fmt.Printf("Face for z=%d:\n", k+1)
        for j := 0; j < n; j++ {
            fmt.Println(rotatedX[k][j])
        }
        fmt.Println()
    }

    // Print all 6 oblique faces of the cube
    fmt.Println("6 faces for all oblique faces of the cube:")

    // Oblique faces from top-left to bottom-right (xy-plane)
	fmt.Printf("Oblique face (from top-left to bottom-right in xy-plane):\n")
    for d := 0; d < n; d++ {
        for i := 0; i < n; i++ {
            if i < n && d < n {
                fmt.Print(cube[i][i][d], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()

    // Oblique faces from top-right to bottom-left (xy-plane)
	fmt.Printf("Oblique face (from top-right to bottom-left in xy-plane):\n")
    for d := 0; d < n; d++ {
        for i := 0; i < n; i++ {
            if i < n && d < n {
                fmt.Print(cube[i][n-1-i][d], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()

    // Oblique faces from top-left to bottom-right (yz-plane)
	fmt.Printf("Oblique face (from top-left to bottom-right in yz-plane):\n")
    for d := 0; d < n; d++ {
        for j := 0; j < n; j++ {
            if j < n && d < n {
                fmt.Print(cube[d][j][j], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()

    // Oblique faces from top-right to bottom-left (yz-plane)
	fmt.Printf("Oblique face (from top-right to bottom-left in yz-plane):\n")
    for d := 0; d < n; d++ {
        for j := 0; j < n; j++ {
            if j < n && d < n {
                fmt.Print(cube[d][j][n-1-j], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()

    // Oblique faces from top-left to bottom-right (xz-plane)
	fmt.Printf("Oblique face (from top-left to bottom-right in xz-plane):\n")
    for d := 0; d < n; d++ {
        for i := 0; i < n; i++ {
            if i < n && d < n {
                fmt.Print(cube[i][d][i], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()

    // Oblique faces from top-right to bottom-left (xz-plane)
	fmt.Printf("Oblique face (from top-right to bottom-left in xz-plane):\n")
    for d := 0; d < n; d++ {
        for i := 0; i < n; i++ {
            if i < n && d < n {
                fmt.Print(cube[i][d][n-1-i], " ")
            }
        }
        fmt.Println()
    }
	fmt.Println()
}
