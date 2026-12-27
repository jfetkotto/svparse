// lrm: 11.5.1 23.4
// expect: error
// kind: semantic
// error-line: 9
// The width of the part-select is 0 in the instance with N = 2 only.
module outer #(parameter int N = 1) ();
  module inner (input logic [7:0] a, output logic b);
    localparam int W = 2 - N;
    assign b = a[1 +: W];
  endmodule
  inner u (.a('0), .b());
endmodule
module top;
  outer #(1) a ();
  outer #(2) b ();
endmodule
