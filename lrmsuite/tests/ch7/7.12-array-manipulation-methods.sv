// lrm: 7.12
// expect: pass
// The checks run in simulation; a tool that only elaborates cannot fail them.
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
