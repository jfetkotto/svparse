// lrm: 11.12
// expect: pass
module m;
  logic [7:0] a, b;
  logic r;
  let mx(x, y) = (x > y) ? x : y;
  let k = 5;
  let typed(logic [7:0] x, int y = 1) = x + y;
  initial begin
    r = mx(a, b);
    r = k;
    r = typed(a);
    r = typed(a, 2);
  end
endmodule
