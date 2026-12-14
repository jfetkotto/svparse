
`define var_nand(dly) nand #dly     // define a nand with variable delay
`var_nand(2) g121 (q21, n10, n11);

`define var_nand2(dly) nand          // define a nand with variable delay \
                                     /* this is a block comment
                                        embedded in a multi-line macro */ \
                           #dly      // this is the end of the macro definition
`var_nand2(2) g122 (q21, n10, n11);

`define var_nand3(dly) nand          /* this is a block comment
                                        embedded in a multi-line macro */ #dly
`var_nand3(2) g123 (q21, n10, n11);

module main;

`define TEST """
many
many
more
lines""" // end of macro

initial $display(`TEST);

endmodule
