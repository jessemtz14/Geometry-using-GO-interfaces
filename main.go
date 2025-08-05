// 
// Jesus Martinez
// 658653608
// CS 341
// Project 5: Geometry Using Go Interfaces
// 
// This program creates a simple drawing tool for basic shape generation using Go interfaces.
// Users can specify a display size and draw rectangles, triangles, and circles in different colors.
// The final drawing can be saved to a .ppm file. The program checks for boundary conditions and valid colors.

package main

import (
	"fmt"
    "os"
)

var display Display

// introMessage()
// Prints the intro message for the program
func introMessage() {
    fmt.Println("Project 5: Geometry Using Go Interfaces")
	fmt.Println("CS 341, Spring 2025")
	fmt.Println("")
	fmt.Println("This application allows you to draw various shapes")
	fmt.Println("of different colors via interfaces in Go.")
	fmt.Println("")
}
// menu()
// Prints the menu options
func menu() {
    fmt.Println("")
        fmt.Println("Select a shape to draw: ")
        fmt.Println("	 R for a rectangle")
        fmt.Println("	 T for a triangle")
        fmt.Println("	 C for a circle")
        fmt.Println(" or X to stop drawing shapes.")
        fmt.Print("Your choice --> ")
}
// getRectanglePoints()
// Prompts the user to enter coordinates and Assigns the points for the rectangle
func getRectanglePoints(x1, y1, x2, y2 *int, colorName *string) {
    fmt.Print("Enter the X and Y values of the lower left corner of the rectangle: ")
    fmt.Scan(x1, y1) // Get x1 and y1 

    fmt.Print("Enter the X and Y values of the upper right corner of the rectangle: ")
    fmt.Scan(x2, y2) // Get x2 and y2

    fmt.Print("Enter the color of the rectangle: ")
    fmt.Scan(colorName) // Get color
}
// getCirclePoints()
// Prompts the user to enter coordinates and assigns the points for the circle
func getCirclePoints(cx, cy, r *int, colorName *string) {
    fmt.Print("Enter the X and Y values of the center of the circle: ")
    fmt.Scan(cx, cy) // Get the center point 

    fmt.Print("Enter the value of the radius of the circle: ")
    fmt.Scan(r) // Get radius

    fmt.Print("Enter the color of the circle: ")
    fmt.Scan(colorName) // Get color 
}
// getTrianglePoints
// Prompts the user to enter coordinates and assigns the points for the triangle
func getTrianglePoints(x1, y1, x2, y2, x3, y3 *int, colorName *string) { 
    fmt.Print("Enter the X and Y values of the first point of the triangle: ")
    fmt.Scan(x1, y1) // Get first point from user

    fmt.Print("Enter the X and Y values of the second point of the triangle: ")
    fmt.Scan(x2, y2) // Get second point from user

    fmt.Print("Enter the X and Y values of the third point of the triangle: ")
    fmt.Scan(x3, y3) // Get third point from user

    fmt.Print("Enter the color of the triangle: ")
    fmt.Scan(colorName) // Get color name from user
}

func main() {
	// Print intro message
    introMessage()

    // Dimension prompt: Ask user for dimensions for display
    var width, height int // Width and Height variables
    fmt.Print("Enter the number of rows (x) that you would like the display to have: ")
    fmt.Scanln(&width) // Get and store width
    fmt.Print("Enter the number of columns (y) that you would like the display to have: ")
    fmt.Scanln(&height) // Get and store height

    // Initialize the screen with the users input
    display.initialize(width, height)

    // Menu loop
    for {
        // Menu options
        menu()

        var menuOption string
        fmt.Scanln(&menuOption) // Get menu option from user
        
        // Check for Exit condition
        if menuOption == "X" || menuOption == "x" {
            break // Leave the loop
        }

        // Create variables for the shapes
        var shape geometry // Create shape variable
        var colorName string // Variable to store the name of the color the user selects
        var shapeType string // Store the shape type

        // Check for other menu options
        if menuOption == "R" || menuOption == "r" {
            shapeType = "Rectangle" // Assign 'rectangle' to print message later
            var x1, y1, x2, y2 int // Variables to store the coordinate values
            
            getRectanglePoints(&x1, &y1, &x2, &y2, &colorName)

            color := ValidColors[colorName] // Look up color in map

            shape = Rectangle{ll: Point{x1,y1}, ur: Point{x2,y2}, c: color} // Create rectangle

            fmt.Println(shape.printShape()) // Print the shape info

        } else if menuOption == "T" || menuOption == "t" {
            shapeType = "Triangle" // Assign 'triangle' to print message later
            var x1, y1, x2, y2, x3, y3 int // Variables for each point of the triangle
            
            getTrianglePoints(&x1, &y1, &x2, &y2, &x3, &y3, &colorName)
            
            color := ValidColors[colorName] // Look up color in map

            shape = Triangle{ pt0: Point{x1,y1}, pt1: Point{x2, y2}, pt2: Point{x3, y3}, c: color} // Create triangle 
            
            fmt.Println(shape.printShape()) // Print the shape info

        } else if menuOption == "C" || menuOption == "c" {
            shapeType = "Circle" // Assign 'circle' to print message later
            var cx, cy, r int // point variables
            
            getCirclePoints(&cx, &cy, &r, &colorName) 
            
            color := ValidColors[colorName] // Look up color in map

            shape = Circle{center: Point{cx, cy}, r: r, c: color} // Create circle

            fmt.Println(shape.printShape()) // Print the shape info

        } else { // Unknown command
            fmt.Println("**Error, unknown command. Try again.")
        }
        // Draw the shape and check for error
        if err := shape.draw(&display); err != nil {
            switch err{
                case outOfBoundsErr:
                    fmt.Println(outOfBoundsErr)
                case colorUnknownErr:
                    fmt.Println(colorUnknownErr)
            }   
            continue
        } else {
            fmt.Printf("%s drawn successfully.\n", shapeType)
            
        }

    }
	
    // Save PPM file
    fmt.Print("Enter the name of the .ppm file in which the results should be saved: ")
    var filename string
    fmt.Scan(&filename) // Get filename

    if err := display.screenShot(filename); err != nil{
        fmt.Println(err)
    } else {
        fmt.Println("Done. Exiting program...")
        os.Exit(0)
    }
}
