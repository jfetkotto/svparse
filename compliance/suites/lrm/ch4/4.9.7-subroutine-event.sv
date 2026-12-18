// lrm: 4.9.7
// expect: pass
// Subroutine arguments are copied in on the call and out on the return.
module m;
  task automatic bump(inout int v); v = v + 1; endtask
  initial begin
    int x = 1;
    bump(x);
    bump(x);
    if (x != 3) $error("inout argument not copied back");
  end
endmodule
