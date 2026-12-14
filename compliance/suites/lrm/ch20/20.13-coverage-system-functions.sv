// lrm: 20.13
// expect: pass
// The coverage system functions control and query coverage by scope.
module m;
  int r;
  initial begin
    r = $coverage_control(`SV_COV_START, `SV_COV_TOGGLE, `SV_COV_MODULE, "m");
    r = $coverage_get_max(`SV_COV_TOGGLE, `SV_COV_MODULE, "m");
    r = $coverage_get(`SV_COV_TOGGLE, `SV_COV_MODULE, "m");
    r = $coverage_merge(`SV_COV_TOGGLE, "name");
    r = $coverage_save(`SV_COV_TOGGLE, "name");
  end
endmodule
