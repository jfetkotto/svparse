// lrm: 6.22.2 13.5.2
// expect: pass
module top;
  bit [0:7] q[$:3];
  typedef bit [7:0] queue_t[$];
  task automatic consume(ref queue_t data);
    data.delete();
  endtask
  initial consume(q);
endmodule
