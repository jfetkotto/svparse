// lrm: 35.5.3 35.5
// expect: pass
// A context import may call exported subroutines and reach the scope it was
// called from.
module m;
  import "DPI-C" context function int c_scope();
  import "DPI-C" context task c_wait(input int n);
  export "DPI-C" function sv_cb;
  function void sv_cb(); endfunction
endmodule
