// lrm: 7.8.1
// expect: pass
// A wildcard index accepts integral values; it is not a legal index in some
// operations.
module m;
  int a [*];
  int n;
  initial begin
    a[3] = 1;
    a[8'hFF] = 2;
    n = a.size();
    n = a.exists(3);
    a.delete(3);
  end
endmodule
