// lrm: 6.22.2 7.6 13.5.2
// expect: pass
module top;
  bit [0:7] src[2][$:3];
  typedef bit [7:0] queue_t[$];
  queue_t dst[2];
  task automatic consume(ref queue_t data);
    data.delete();
  endtask
  initial begin
    // Array assignment requires equivalent queue types for the inner dimension.
    dst = src;
    consume(src[0]);
  end
endmodule
