// lrm: 11.4.14, 23.10
// expect: error
// kind: semantic
// error-line: 14
module s #(parameter int N = 2) ();
  class node;
    logic [N-1:0] q;
  endclass
  node k = new;
endmodule
module m;
  s #(5) u ();
  logic [3:0] v;
  initial v = {>>{u.k.q}};
endmodule
