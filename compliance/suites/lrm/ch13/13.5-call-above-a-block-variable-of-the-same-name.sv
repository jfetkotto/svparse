// lrm: 13.5 23.8.1
// expect: pass
// The variable f of block g is declared below the call, so the call reaches
// the function f of the enclosing module (LRM 6.5, 23.8.1).
module m;
  function int f(int a); return a + 1; endfunction
  int x;
  if (1) begin : g
    localparam int P = f(1);
    if (P != 2) $error("f(1) is the function of the module");
    initial x = f(1);
    int f;
    assign f = x;
  end
endmodule
