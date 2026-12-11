// lrm: 20.15 20.15.1 20.15.2 20.15.3 20.15.4 20.15.5 20.15.6
// expect: pass
module m;
  integer id, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    $q_add(id, 1, 2, status);
    $q_remove(id, v, t, status);
    $q_full(id, status);
    $q_exam(id, 1, v, status);
  end
endmodule
