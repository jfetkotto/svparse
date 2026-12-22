// lrm: 23.8.1 23.8
// expect: pass
// The upward search starts in the scope that holds the instance, here the
// generate block g of top, and goes on outward through the enclosing scopes
// (LRM 23.8 step b): f is declared in g.
module child;
  int a;
  initial a = f(4);
endmodule
module top;
  if (1) begin : g
    function automatic int f(int x); return x; endfunction
    child c ();
  end
endmodule
