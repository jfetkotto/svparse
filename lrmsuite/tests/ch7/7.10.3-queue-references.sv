// lrm: 7.10.3
// expect: pass
module m;
  int q [$] = '{1, 2, 3};
  task automatic t(ref int r);
    r = 5;
  endtask
  initial begin
    t(q[1]);
  end
endmodule
