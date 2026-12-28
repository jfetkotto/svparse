// lrm: 11.4.14.3, 23.10
// expect: error
// kind: semantic
// error-line: 15
module s #(parameter int N = 8) ();
  class node;
    logic [N-1:0] q;
  endclass
  node k = new;
endmodule
module m;
  s #(5) u ();
  logic [7:0] v;
  initial begin
    {>>{v}} = u.k.q;
  end
endmodule
