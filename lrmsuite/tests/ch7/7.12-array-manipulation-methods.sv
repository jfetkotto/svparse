// lrm: 7.12
// expect: pass
module m;
  int q [$] = {3, 1, 2};
  int s;
  initial begin
    s = q.sum();
    q.sort();
    q.reverse();
    if (q.min()[0] != 1) $error("min");
  end
endmodule
