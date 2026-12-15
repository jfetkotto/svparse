// lrm: 20.15.2 20.15
// expect: pass
// $q_add adds an entry with a job id and value.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    $q_add(id, 1, 2, status);
  end
endmodule
