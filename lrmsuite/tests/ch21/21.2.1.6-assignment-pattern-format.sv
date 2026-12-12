// lrm: 21.2.1.6 21.2.1
// expect: pass
// %p prints an aggregate as an assignment pattern.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  int arr [2] = '{1, 2};
  initial begin
    $display("%p %0p", arr, arr);
  end
endmodule
