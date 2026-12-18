// lrm: 35.2 35.3
// expect: pass
// SystemVerilog imports foreign functions and exports its own to the C
// layer, with the same calling syntax as native subroutines.
module m;
  import "DPI-C" function int c_add(int a, int b);
  export "DPI-C" function sv_twice;
  function int sv_twice(int a); return 2 * a; endfunction
  int n;
  initial n = c_add(1, 2);
endmodule
