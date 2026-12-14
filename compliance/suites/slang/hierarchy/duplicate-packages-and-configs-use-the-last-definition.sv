
package p; localparam V = 1; endpackage
package p; localparam V = 2; endpackage

module m1; endmodule
module m2; localparam int W = p::V; endmodule

config c; design m1; endconfig
config c; design m2; endconfig
