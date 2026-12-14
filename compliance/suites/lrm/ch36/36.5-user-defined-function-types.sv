// lrm: 36.5
// expect: pass
// A user-defined system function returns an integer by default, or a sized or
// real value its application declares.
module m;
  int n;
  real r;
  initial begin
    n = $my_size_func();
    r = $my_real_func(1.5);
  end
endmodule
