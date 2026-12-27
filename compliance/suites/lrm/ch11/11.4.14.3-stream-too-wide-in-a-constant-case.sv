// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 9
module s #(parameter int N = 8) (input logic [N-1:0] a, output logic [15:0] w);
  always_comb
    case (N)
      8: w = {<<{a}};
      16, 32: w = {<<{a}};
      default: w = '0;
    endcase
endmodule
module m;
  logic [31:0] a;
  logic [15:0] w;
  s #(32) x (.a(a), .w(w));
endmodule
