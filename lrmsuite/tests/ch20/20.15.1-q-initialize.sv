// lrm: 20.15.1 20.15
// expect: pass
// $q_initialize makes a queue of a type (1 FIFO, 2 LIFO) and length.
module m;
  integer id = 1, status, v, t;
  initial begin
    $q_initialize(id, 1, 5, status);
  end
endmodule
