// lrm: A.6.4 A.6.5 A.6.6 A.6.7 A.6.8 A.6.9
// expect: pass
module m;
  int a, b;
  int arr [2];
  logic clk;
  event e;
  task t(int x); endtask
  function int f(); return 0; endfunction
  initial begin
    lbl: a = 1;
    a <= 1; a += 1; a++; --a;
    a = #1 b; a <= @(posedge clk) b; a = repeat (2) @(clk) b;
    #1; #1 a = 1; @(posedge clk); @(clk or a); @(*); wait (a); wait (a) b = 1;
    -> e; ->> e;
    if (a) b = 1; else if (b) a = 1; else a = 0;
    unique if (a) b = 1; priority if (a) b = 1; unique0 if (a) b = 1;
    case (a) 1: ; default: ; endcase
    casez (a) 1: ; endcase
    casex (a) 1: ; endcase
    unique case (a) 1: ; endcase
    case (a) inside 1, [2:3]: ; endcase
    for (int i = 0; i < 2; i++) ;
    foreach (arr[i]) a = arr[i];
    while (a) a--;
    do a++; while (a < 3);
    repeat (2) ;
    forever break;
    t(1); void'(f()); f();
    disable fork; wait fork;
  end
endmodule
