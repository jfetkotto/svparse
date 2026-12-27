// lrm: 13.4.1
// expect: pass
module l #(parameter int N = 4) ();
  function automatic logic [N-1:0] f(input logic [N-1:0] x);
    return x;
  endfunction
endmodule
module m;
  l #(32) u ();
  logic [31:0] w;
  initial begin
    {>>{w}} = u.f(w);
    {>>{w}} = $root.m.u.f(w);
  end
endmodule
