// lrm: 20.15.3 20.15
// expect: pass
// $q_remove takes an entry, giving its job id and value.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    $q_remove(id, v, t, status);
  end
endmodule
