// lrm: A.8.2
// expect: pass
// Function, method and system calls, with positional or named arguments.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  function int f(int x, int y = 0); return x; endfunction
  initial begin
    a = f(1); a = f(.x(1), .y(2)); a = f(1, );
    a = $bits(a); a = $clog2(a); s = $sformatf("x");
    a = s.len(); a = arr.sum(); a = arr.sum() with (item * 2);
  end
endmodule
