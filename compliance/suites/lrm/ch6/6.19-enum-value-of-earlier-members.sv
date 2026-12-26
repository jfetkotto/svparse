// lrm: 6.19
// expect: pass
// A value can be made of other enum named constants and constant functions of
// them, whatever is asked for first.
package p;
  typedef enum {PA = 5, PB = PA * 2, PC = PB * 2, PD} t;
endpackage
module top;
  typedef enum {A = 2, B = A * 2, C, D = 9 + B, E = $clog2(D) - 4, F = f(D), G} t;
  function automatic int f(int x);
    return x + A;
  endfunction
  localparam t x = G;
  if (x != 16) $error("G = %0d", x);
  if (A != 2 || B != 4 || C != 5 || D != 13 || E != 0 || F != 15) $error("wrong value");
  if (p::PB != 10 || p::PC != 20 || p::PD != 21) $error("wrong value in the package");
endmodule
