// lrm: 6.21
// expect: pass
// A static variable of a subroutine can be named from outside.
module m;
  task t; static int count = 0; count++; endtask
  initial begin
    t();
    $display(t.count);
  end
endmodule
