// 
// draw.go
// Jesse Martinez
// 658653608
// CS 341
// Project 5: Geometry Using Go Interfaces

// This tile defines functions for creating shapes like a rectangle, circle, or a triangle
// onto a virtual screen in Go. It includes different implementations for drawing pixels, whether
// or not points are valid, and handling shape specific drawing logic. All of the shapes drawn using the 
// coordinates entered by the user and places them on a 2D screen grid.

// Key functions:
// draw(rectangle) : Renders a rectangle by changing the rgb values and printing them to the ppm file
// draw(triangle) : Renders a triangle by changing the rgb values and printing them to the ppm file
// draw(circle) : Renders a circle by changing the rgb values and printing them to the ppm file
// drawPixel : sets the pixel if it is within bounds
// outOfBounds : checks if a point is out of the screen dimensions

package main

import (
	"errors"
	"fmt"
	"math"
	"os"
)

// ----------------------------------------------------------------------
//
// Define Color type
// DONE: implement Color as a struct to hold the rgb integer values
type Color struct{
	red, green, blue int
	name string
}
// Color map
// TODO: create a map, of type color, with all valid colors
var ValidColors = map[string] Color {
	"red": {255,0,0,"red"},
	"green": {0,255,0,"green"},
	"blue": {0,0,255, "blue"},
	"yellow": {255,255,0, "yellow"},
	"orange": {255,164,0, "orange"},
	"purple": {128,0,128, "purple"},
	"brown": {165,42,42, "brown"},
	"black": {0,0,0, "black"},
	"white": {255,255,255, "white"},
}

// Point struct
//
//	x: the x position of the point
//	y: the y position of the point
type Point struct {
	x, y int
}

// Rectangle struct
//
//	ll: a Point representing the lower-left corner of tihe rectangle
//	ur: a Point representing the upper-right corner of the rectangle
//	c: the color of the rectangle
type Rectangle struct {
	ll, ur Point
	c      Color
}

// Triangle struct
//
//	pt0: a Point representing the first point of the triangle
//	pt1: a Point representing the second point of the triangle
//	pt2: a Point representing the third point of the triangle
//	c: the color of the triangle
type Triangle struct {
	pt0, pt1, pt2 Point
	c             Color
}

// Circle struct
//
//	center: a Point representing the center of the circle
//	r: an integer representing the radius of the circle
//	c: the color of the circle
type Circle struct {
	center Point
	r      int
	c      Color
}

// Display struct
//
//	maxX: the dimension of the display on the X-axis
//	maxY: the dimension of the display on the Y-axis
//	matrix: a slice of slices in which each element represents
//			the current color on the display for the given pixel
type Display struct {
	maxX, maxY int
	matrix     [][]Color
}

// Geometry interface
// Each type that implements this interface should implement the following methods:
//
//	draw() - Draw the filled-in shape on the screen
//	printShape() - Print the type of the object
type geometry interface {
	draw(scn screen) (err error)
	printShape() (s string)
}

// Screen interface
// Each type that implements this interface should implement the following methods:
//
//	initialize() - 	Initialize a screen of maxX times maxY
//				   	Called before any other method in screen interface
//				   	Clears the screen so that it is all white
//	getMaxXY() - 	Retrieve and return the maxX and maxY dimensions of the screen
//	drawPixel() -	Draw the pixel with a given color at a given location
//	getPixel() - 	Retrieve and return the color of the pixel at a given location
//	clearScreen() - Clear the whole screen by setting each pixel to white
//	screenShot() - 	Write the screen to a .ppm file
//					(which you can then view graphically with an image viewer)
type screen interface {
	initialize(x, y int)
	getMaxXY() (x, y int)
	drawPixel(x, y int, c Color) (err error)
	getPixel(x, y int) (c Color, err error)
	clearScreen()
	screenShot(f string) (err error)
}

// Package level variables for errors
//
//	outOfBoundsErr - Thrown when the figure is out of bounds of the screen
//	colorUnknownErr - Thrown when a Color is not valid
var outOfBoundsErr error
var colorUnknownErr error

// ----------------------------------------------------------------------
//
// init()
// Called before main(), sets the package level variables for errors
func init() {
	outOfBoundsErr = errors.New("**Error: Attempt to draw a figure out of bounds of the screen.")
	colorUnknownErr = errors.New("**Error: Attempt to use an invalid color.")
}

// ----------------------------------------------------------------------
//
// outOfBounds()
// Check if a given point would go out of bounds of the screen (return true)
// or not (return false)
func outOfBounds(p Point, scn screen) bool {
	// TO DO: Implement this function
	maxX, maxY := scn.getMaxXY() // screen size
	// If point is out of bounds, return true
	return p.x < 0 || p.y < 0 || p.x >= maxX || p.y >= maxY
}

// ----------------------------------------------------------------------
//
// colorUnknown()
// Check if a given color is valid (return true) or not (return false)
func colorUnknown(c Color) bool {
	// DONE: Implement this function
	//check the map for the colors
	_, valid := ValidColors[c.name]
	return !valid
}

// ----------------------------------------------------------------------
//
// draw() method with Rectangle receiver
// Draws a filled in rectangle
func (rect Rectangle) draw(scn screen) (err error) {
	// Check bound validity
    if outOfBounds(rect.ll, scn) || outOfBounds(rect.ur, scn) {
        return outOfBoundsErr
    }
    // Check color
    if colorUnknown(rect.c) {
        return colorUnknownErr
    }

    // Loop through shape and draw pixels
	for x := rect.ll.x ; x < rect.ur.x ; x++ {
		for y := rect.ll.y ; y < rect.ur.y ; y++ {
			scn.drawPixel(x, y, rect.c)
		}
    }
	return nil 
}

// ----------------------------------------------------------------------
//
// printShape() method with Rectangle receiver
// Prints the type (a Rectangle)
func (rect Rectangle) printShape() string {
	return fmt.Sprintf("Rectangle: (%d,%d) to (%d,%d)", rect.ll.x, rect.ll.y, rect.ur.x, rect.ur.y)
}

// ----------------------------------------------------------------------
//
// draw() method with Triangle receiver
// Draws a filled in triangle
// Reference: https://gabrielgambetta.com/computer-graphics-from-scratch/07-filled-triangles.html
//
// interpolate() is a helper function
func interpolate(l0, d0, l1, d1 int) (values []int) {
	a := float64(d1-d0) / float64(l1-l0)
	d := float64(d0)

	count := l1 - l0 + 1
	for ; count > 0; count-- {
		values = append(values, int(d))
		d = d + a
	}
	return
}
// min()
// Returns the minimum value among three integers.
// It compares each pair to determine the smallest value
func min(a, b, c int) int {
	if a < b && a < c {
		return a // a is less than both b and c
	} else if b < c {
		return b // b is less than c and a was not the smallest
	}
	return c // c is the smallest
}
// max()
// Returns the maximum value among three integers. 
// It compares each pair to determine the largest value
func max(a, b, c int) int {
	if a > b && a > c {
		return a // a is greater than both b and c
	} else if b > c {
		return b // b is greater than c and a was not the largest
	}
	return c // c is the largest
}
// minSlice()
// Returns the smallest value from a slice of integers. 
// It returns through the slice and tracks the lowest value found.
func minSlice(slice []int) int {
	min := slice[0] // Initialize min to the first element in the slice
	for _, val := range slice { // Loop through each value in the slice
		if val < min { // If the current value is less than the current minimum 
			min = val // Update min to the smaller value
		}
	}
	return min // return the smallest value found
}
// maxSlice()
// Returns the largest value from a slice of integers
// It iterates through the slice and tracks the highest value found
func maxSlice(slice []int) int {
	max := slice[0] // Initialize max to the first element in the slice 
	for _, val := range slice { // Loop through each value in the slice
		if val > max { // If the current value is greater than the current maximum
			max = val // Update max to the larger value 
		}
	}
	return max // Return the largest value found
}

// draw() triangle
// Renders a triangle on the screen. 
// It first checks for drawing constraints (bounds and color).
// The function sorts the triangles vertices by y coordinate, calculates edge interpolations, 
// and then fills in pixels between left and right edges line-by-line from top to bottom
// Returns an error if the triangle is out of bounds or has an unknown color 
func (tri Triangle) draw(scn screen) (err error) {
	// Check if drawing this triangle would cause either error
	// Check the bounds 
	minX := min(tri.pt0.x, tri.pt1.x, tri.pt2.x)
	maxX := max(tri.pt0.x, tri.pt1.x, tri.pt2.x)
	minY := min(tri.pt0.y, tri.pt1.y, tri.pt2.y)
	maxY := max(tri.pt0.y, tri.pt1.y, tri.pt2.y)

	maxR, maxC := scn.getMaxXY()
	if minX < 0 || minY < 0 || maxX >= maxC || maxY >= maxR {
		return outOfBoundsErr
	}
	if colorUnknown(tri.c) {
		return colorUnknownErr
	}

	y0 := tri.pt0.y
	y1 := tri.pt1.y
	y2 := tri.pt2.y

	// Sort the points so that y0 <= y1 <= y2
	if y1 < y0 {
		tri.pt1, tri.pt0 = tri.pt0, tri.pt1
	}
	if y2 < y0 {
		tri.pt2, tri.pt0 = tri.pt0, tri.pt2
	}
	if y2 < y1 {
		tri.pt2, tri.pt1 = tri.pt1, tri.pt2
	}
	x0, y0, x1, y1, x2, y2 := tri.pt0.x, tri.pt0.y, tri.pt1.x, tri.pt1.y, tri.pt2.x, tri.pt2.y

	x01 := interpolate(y0, x0, y1, x1)
	x12 := interpolate(y1, x1, y2, x2)
	x02 := interpolate(y0, x0, y2, x2)

	// Concatenate the short sides
	x012 := append(x01[:len(x01)-1], x12...)

	// Determine which is left and which is right
	var x_left, x_right []int
	m := len(x012) / 2
	if x02[m] < x012[m] {
		x_left = x02
		x_right = x012
	} else {
		x_left = x012
		x_right = x02
	}

	// Determine the bounding box of the triangle by finding the minimum and maximum x-values
	// from the x_left and x_right slices (which represents the horizontal extents of the triangle at each y)
	startX := minSlice(x_left)
	endX := maxSlice(x_right)
	startY := y0
	endY := y2

	// Iterate over each pixel within the bounds 
	// For each (x,y) coordinate, check if the x-value lies between the left and right bounds
	// of the triangle at the y-coordinate. If so, draw the pizel with the triangle's color 
	for x := startX; x <= endX; x++ {
		for y := startY; y <= endY; y++ {
			if x >= x_left[y - startY] && x <= x_right[y - startY] {
				scn.drawPixel(x, y, tri.c)
			}
		}
	}

	return nil
}

// ----------------------------------------------------------------------
//
// printShape() method with Triangle receiver
// Prints the type (a Triangle)
func (tri Triangle) printShape() string {
	return fmt.Sprintf("Triangle: (%d,%d), (%d,%d), (%d,%d)", 
					   tri.pt0.x, tri.pt0.y,
					   tri.pt1.x, tri.pt1.y,
					   tri.pt2.x, tri.pt2.y,)
}

// ----------------------------------------------------------------------
//
// draw() method with Circle receiver
// Draws a filled in circle
// Reference: https://www.redblobgames.com/grids/circle-drawing/
//
// insideCircle() is a helper function
func insideCircle(center, tile Point, r float64) (inside bool) {
	var dx float64 = float64(center.x - tile.x)
	var dy float64 = float64(center.y - tile.y)
	var distance float64 = math.Sqrt(dx*dx + dy*dy)
	return distance <= r
}

// draw() circle
// Renders a circle onto the screen.
// It first checks for color validity, returns an error if color is unknown.
// Then we get the starting and ending positions for the x and y coordinates, then check the bounds
// Then it iterates over a square-bounding box around the circle and fills in the pixels
//
func (circ Circle) draw(scn screen) (err error) {
	// Get the starting/ending positions for x and y
    startY := circ.center.y - circ.r
    endY := circ.center.y + circ.r
    startX := circ.center.x - circ.r
    endX := circ.center.x + circ.r 

    // Check bounds
    if outOfBounds(Point{startX, startY}, scn) || outOfBounds(Point{endX, endY}, scn) {
        return outOfBoundsErr
    }
	
	// Check color
    if colorUnknown(circ.c) {
        return colorUnknownErr
    }
	// Iterate through each point (x,y) in the bounding box
	for x := startX ; x < endX ; x++ { 
		for y := startY; y < endY; y++ {
			// Check if the current point lies inside the circle
			if insideCircle(circ.center, Point{x, y}, float64(circ.r)) {
				scn.drawPixel(x, y, circ.c) // If so, draw the pixel
			}
		}
	}
	return nil
}

// ----------------------------------------------------------------------
//
// printShape() method with Circle receiver
// Prints the type (a Circle)
func (circ Circle) printShape() string {
	return fmt.Sprintf("Circle: centered around (%d,%d) with radius %d", circ.center.x, circ.center.y, circ.r)
}

// ----------------------------------------------------------------------
//
// clearScreen() method with Display pointer receiver
// Clears the screen by resetting it to white
func (display *Display) clearScreen() {
	// TO DO: Implement this method
    //loop through every pixel in the matrix and set the color to white
    for i := range display.matrix {
        for j := range display.matrix[i] {
            display.matrix[i][j] = ValidColors["white"]
        }
    }
}

// ----------------------------------------------------------------------
//
// initialize() method with Display pointer receiver
// Initializes a screen of maxX times maxY
// Clears the screen so that it is all white
func (display *Display) initialize(x, y int) {
	// TO DO: Implement this method
	display.maxX = x // store number of rows
	display.maxY = y // store number of columns

	//create a slice of slices for the pixels and initialize the color 
	display.matrix = make([][]Color, display.maxX)
	for i := 0 ; i < display.maxX ; i++ {
		display.matrix[i] = make([]Color, display.maxY)
		for j := 0 ; j < display.maxY; j++ {
			display.matrix[i][j] = ValidColors["white"] //initialize every pixel to white
		}
	}
}

// ----------------------------------------------------------------------
//
// getMaxXY() method with Display pointer receiver
// Retrieve and return the maxX and maxY dimensions of the screen
func (display *Display) getMaxXY() (x, y int) {
	return display.maxX , display.maxY 
}

// ----------------------------------------------------------------------
//
// drawPixel() method with Display pointer receiver
// Draw the pixel with a given color at a given location
func (display *Display) drawPixel(x, y int, c Color) (err error) {
	// TO DO: Implement this method
	// Check the bounds, if out, then return error
	if x < 0 || y < 0 || x >= display.maxX || y >= display.maxY{
		return outOfBoundsErr
	}
	// Check color validity
	if colorUnknown(c) {
		return colorUnknownErr
	}
	// If checks are fine, then set the pixels
	display.matrix[x][y] = c

	return nil // Return nothing if all goes well
}

// ----------------------------------------------------------------------
//
// getPixel() method with Display pointer receiver
// Retrieve and return the color of the pixel at a given location
func (display *Display) getPixel(x, y int) (c Color, err error) {
	// TO DO: Implement this method
	// check bounds
	if x < 0 || y < 0 || x >= display.maxX || y >= display.maxY{
		return Color{}, outOfBoundsErr
	}
	return display.matrix[x][y], nil // return the color of that pixel
}

// ----------------------------------------------------------------------
//
// screenShot() method with Display pointer receiver
// Write the screen to a .ppm file
// (which you can then view graphically with an image viewer)
func (display *Display) screenShot(f string) (err error) {
    //create a new .ppm file
	file, e := os.Create(f + ".ppm")
	err = e
	if err != nil {
		fmt.Println("**Error creating ppm file: ", err)
		return
	}
    defer file.Close() //wait to close the file until function ends

    fmt.Fprintln(file, "P3") // magic #
    fmt.Fprintln(file, display.maxX, display.maxY) //display width/height
    fmt.Fprintln(file, "255") // white

    //Go through each pixel and print its data
    for i := 0 ; i < display.maxX ; i++ {
        for j := 0 ; j < display.maxY ; j++ {
            p := display.matrix[i][j] // Assign pixel 
            fmt.Fprintf(file, "%d %d %d ", p.red, p.green, p.blue) // RGB vals
        }
        fmt.Fprintln(file) // New line
    }
    
	return nil
}
