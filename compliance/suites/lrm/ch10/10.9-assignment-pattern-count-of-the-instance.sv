// lrm: 10.9
// expect: pass
module s #(parameter int N = 1, parameter type T = logic [7:0]) ();
  localparam int L = N - 1;
  int a [N];
  int b [L] = '{1, 2};
  T v;
  struct { int k; logic m [N]; } r = '{0, '{1'b0, 1'b1, 1'b0}};
  class c;
    int p [N] = '{1, 2, 3};
  endclass
  c h = new;
  if (N == 1) begin : one
    initial a = '{1};
  end
  else begin : more
    initial a = '{1, 2, 3};
  end
  initial v = '{1'b1, 1'b0};
endmodule
module m;
  s #(3, logic [1:0]) u ();
endmodule
