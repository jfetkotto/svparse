// lrm: 20.15.4 20.15
// expect: pass
// $q_full returns 1 when the queue has no room.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
    v = $q_full(id, status);
  end
endmodule
