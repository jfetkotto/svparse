// lrm: 20.15.6 20.15
// expect: pass
// Each stochastic task sets its status output, 0 meaning success.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    if (status != 0) $error("status %0d", status);
  end
endmodule
