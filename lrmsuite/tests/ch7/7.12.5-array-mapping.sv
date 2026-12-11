// lrm: 7.12.5
// expect: pass
module m;
  int a [] = '{1, 2, 3};
  string s [];
  int b [];
  initial begin
    b = a.map(x) with (x * 2);
    s = a.map with ($sformatf("%0d", item));
  end
endmodule
