// lrm: 13.3.2 13.3
// expect: pass
// A static task has one copy of its variables, which keep their values
// between calls.
module m;
  task count(output int n);
    int calls;
    calls++;
    n = calls;
  endtask
  initial begin
    int a, b;
    count(a);
    count(b);
    if (a != 1 || b != 2) $error("static task variable did not persist");
  end
endmodule
