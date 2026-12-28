// lrm: 10.10
// expect: pass
module s #(parameter int N = 1) ();
  int a [N];
  initial a = {1, 2, 3};
  for (genvar i = 2; i < N; i++) begin : g
    int b [i];
    initial b = {1, 2};
  end
endmodule
module m;
  s #(3) u ();
endmodule
