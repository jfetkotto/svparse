// lrm: 13.3 13.3.1 13.3.2
// expect: pass
module m;
  int n;
  task t1; n = 1; endtask
  task t2(); n = 2; endtask
  task automatic t3(input int a, output int b, inout int c, ref int d);
    b = a; c++; d = 0;
  endtask
  task automatic t4(int a, b); n = a + b; endtask
  task static t5; n = 5; endtask
  task t6(input int a = 1, int b = 2); n = a + b; endtask
  task t7;
    input int a;
    output int b;
    b = a;
  endtask
  task t8; #1 n = 8; endtask
  initial begin
    int o, io;
    t1; t2(); t4(1, 2); t6; t6(5); t6(.b(7));
    t3(1, o, io, n);
    t7(1, o);
  end
endmodule : m
