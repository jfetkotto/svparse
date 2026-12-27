// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 8
module s #(parameter int N = 7) ();
  logic [6:0] v;
  wire [N-1:0] w;
  assign {>>{v}} = w;
endmodule
module m;
  s x ();
  s #(3) y ();
endmodule
