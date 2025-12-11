ASCII Art 🖋️
Description
ASCII Art is a Go console program that receives a string and outputs it as a graphical representation using ASCII characters.
The program supports:

Letters (uppercase and lowercase)
Numbers
Special characters
Spaces
Newline characters \n
Each character is displayed as 8 lines of ASCII. Banner templates are stored in the files: standard.txt, shadow.txt, thinkertoy.txt.

Usage
Prerequisites
Make sure you have Go installed:

go version
Run
Run the program with a string argument:
go run . "Hello\nThere"
Examples
Example 1 — Simple string
go run . "hello"
Output:
 _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \  
| | | | |  __/ | | | | | (_) | 
|_| |_|  \___| |_| |_|  \___/  
                              
                              
Example 2 — Mixed case
go run . "HeLlO"
Output:
 _    _          _        _    ____   
| |  | |        | |      | |  / __ \  
| |__| |   ___  | |      | | | |  | | 
|  __  |  / _ \ | |      | | | |  | | 
| |  | | |  __/ | |____  | | | |__| | 
|_|  |_|  \___| |______| |_|  \____/  
                                      
                                      
Example 3 — With numbers and spaces
go run . "1Hello 2There"
Output:
     _    _          _   _                         _______   _                           
 _  | |  | |        | | | |                ____   |__   __| | |                          
/ | | |__| |   ___  | | | |   ___         |___ \     | |    | |__     ___   _ __    ___  
| | |  __  |  / _ \ | | | |  / _ \          __) |    | |    |  _ \   / _ \ | '__|  / _ \ 
| | | |  | | |  __/ | | | | | (_) |        / __/     | |    | | | | |  __/ | |    |  __/ 
|_| |_|  |_|  \___| |_| |_|  \___/        |_____|    |_|    |_| |_|  \___| |_|     \___| 
                                    
                                         
Example 4 — With special characters and newline
go run . "{Hello\nThere}"
Output:
   __  _    _          _   _          
  / / | |  | |        | | | |         
 | |  | |__| |   ___  | | | |   ___   
/ /   |  __  |  / _ \ | | | |  / _ \  
\ \   | |  | | |  __/ | | | | | (_) | 
 | |  |_|  |_|  \___| |_| |_|  \___/  
  \_\                                 
                                      
 _______   _                           __    
|__   __| | |                          \ \   
   | |    | |__     ___   _ __    ___   | |  
   | |    |  _ \   / _ \ | '__|  / _ \   \ \ 
   | |    | | | | |  __/ | |    |  __/   / / 
   |_|    |_| |_|  \___| |_|     \___|  | |  
                                       /_/   

Banners
Available banners:
standard
shadow
thinkertoy
If a character is missing in the banner, it is replaced by a space.
Algorithm Overview
Load the selected banner from a file.
Split the input text into characters and lines (\n).
Convert each character into its 8-line ASCII representation.
Combine all lines into the final ASCII art output.
Print the result to the console.
Project Structure
ascii-art/
├── main.go                   # Main application logic
├── go.mod                    # Go module definition
├── README.md                 # Project documentation
└── banners/                  # ASCII art font files
    ├── standard.txt          # Standard ASCII font
    ├── shadow.txt            # Shadow style font
    └── thinkertoy.txt        # Thinkertoy style font 
Notes
Only standard Go packages are used.
The project helps to practice working with the file system, strings, and arrays in Go.# sci-art
