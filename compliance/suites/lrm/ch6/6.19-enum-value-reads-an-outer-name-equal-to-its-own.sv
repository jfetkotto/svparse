// lrm: 6.19 26.3 23.9
// expect: pass
// A value is made of other enum named constants, and a member is declared only
// after its value, so the A in the value of A is the one of the module.
module top;
  localparam int A = 3;
  if (1) begin : g
    typedef enum {A = A + 1, B} t;
    if (A != 4) $error("A = %0d", A);
    if (B != 5) $error("B = %0d", B);
  end
  function automatic int f(enum {A = A + 1, B} x = B);
    return x;
  endfunction
  if (f() != 5) $error("f() = %0d", f());
endmodule
