// lrm: 7.12.3
// expect: pass
module m;
  int a [] = '{1, 2, 3};
  logic [7:0] b [] = '{8'h0F, 8'hF0};
  int n;
  logic [7:0] v;
  initial begin
    n = a.sum();
    n = a.product();
    n = a.sum with (item * 2);
    v = b.and();
    v = b.or();
    v = b.xor();
    n = a.sum with (int'(item));
  end
endmodule
