// lrm: 20.15.5 20.15
// expect: pass
// $q_exam reports a statistic of the queue chosen by a code.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    $q_exam(id, 1, v, status);
  end
endmodule
