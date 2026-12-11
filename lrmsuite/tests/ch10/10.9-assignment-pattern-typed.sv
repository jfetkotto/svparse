// lrm: 10.9 10.9.1 10.9.2
// expect: pass
module m;
  typedef int arr_t [3];
  typedef struct { int a; byte b; } s_t;
  arr_t x = arr_t'{1, 2, 3};
  s_t y = s_t'{a: 1, b: 2};
  s_t z = '{1, 2};
  int n;
  initial begin
    x = '{4, 5, 6};
    y = s_t'{default: 0};
    n = s_t'{1, 2}.a;
  end
endmodule
