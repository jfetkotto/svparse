`timescale 1ns/1ps
`define A
`ifdef A
module a; endmodule
`ifdef B
module b; endmodule
`endif
`else
module c; endmodule
`endif
module d; endmodule
