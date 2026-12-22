// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 12
// The call is bound to the variable f of block g, declared below it (LRM
// 26.3), not to the function f of the enclosing module, which is searched
// only when g has no match. Only a task or function is called (LRM 13.5).
module m;
  function int f(int a); return a; endfunction
  int x;
  if (1) begin : g
    initial x = f(1);
    int f;
    assign f = x;
  end
endmodule
