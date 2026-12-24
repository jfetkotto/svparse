// lrm: 22.5.1
// expect: pass
// A keyword that a macro use gives is a token of its own beside a name of any
// length.
`define IFF iff
module top;
  logic clk, en;
  logic nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn, nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn, nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn;
  initial begin
    @(posedge nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn`IFF en);
    @(posedge nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn`IFF en);
    @(posedge nnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnnn`IFF en);
  end
endmodule
