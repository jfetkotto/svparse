// lrm: 10.10 11.4.12
// expect: pass
module m;
  typedef int arr_t [2];
  int q [$];
  initial begin
    q = {1, 2};
  end
endmodule
