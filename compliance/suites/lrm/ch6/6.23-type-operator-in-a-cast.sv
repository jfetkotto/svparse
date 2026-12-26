// lrm: 6.23 6.24.1
// expect: pass
// A type reference can be used like a type name in casts: the value is cut to
// the type of the operand, and takes its sign.
module m;
  logic [6:0] w;
  logic signed [3:0] s;
  localparam int A = type(w)'(300);
  localparam int B = type(s)'(15);
  function automatic int f(int x);
    return type(w)'(x);
  endfunction
  if (A != 44) $error("cut to 7 bits");
  if (B != -1) $error("signed");
  if (f(129) != 1) $error("cut in a function");
endmodule
