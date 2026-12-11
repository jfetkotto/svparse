// lrm: 7.5 7.5.1 7.5.2 7.5.3
// expect: pass
module m;
  int d [];
  int e [];
  int n;
  initial begin
    d = new[4];
    d = new[8](d);
    e = new[3]('{1, 2, 3});
    n = d.size();
    e = d;
    d.delete();
    d = '{1, 2, 3};
    d = {d, 4};
  end
endmodule
