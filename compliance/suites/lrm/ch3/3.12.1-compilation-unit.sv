// lrm: 3.12.1
// expect: pass
// Declarations outside any design element belong to the compilation unit.
int unit_var = 3;
typedef int unit_t;
function int unit_f(); return 1; endfunction
parameter int UNIT_P = 2;
module m;
  unit_t x;
  int y = unit_var + unit_f() + UNIT_P;
  int z = $unit::unit_var;
endmodule
