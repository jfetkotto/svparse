// lrm: 20.6.2, 11.4.14.3
// expect: pass
module sub #(parameter int N = 2) ();
  logic [N-1:0] x;
endmodule
module holder ();
  sub #(5) s ();
  class node;
    logic [$bits(s.x)-1:0] q;
  endclass
  node k = new;
  logic [4:0] v;
  initial {>>{v}} = k.q;
endmodule
module m;
  holder h ();
  logic [4:0] v;
  initial {>>{v}} = h.k.q;
endmodule
