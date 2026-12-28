// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 14
interface bus #(parameter int N = 32) (input logic c);
  logic [N-1:0] q;
  clocking cb @(posedge c);
    input d = q;
  endclocking
endinterface
module m;
  logic c;
  logic [31:0] w;
  initial {>>{w}} = b.cb.d;
  bus #(8) b (c);
endmodule
