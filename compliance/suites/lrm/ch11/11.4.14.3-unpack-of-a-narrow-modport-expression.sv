// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 11
interface bus #(parameter int N = 32) ();
  logic [N-1:0] q;
  modport mp (input .d(q));
endinterface
module s (bus.mp p);
  logic [31:0] w;
  initial {>>{w}} = p.d;
endmodule
module m;
  bus #(8) b ();
  s u (b);
endmodule
