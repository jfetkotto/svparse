// lrm: 12.8
// expect: pass
module m;
  int n;
  function int f(int x);
    for (int i = 0; i < 10; i++) begin
      if (i == 2) continue;
      if (i == x) break;
    end
    return x;
  endfunction
  task t; return; endtask
  initial begin
    while (1) begin if (n) break; else continue; end
  end
endmodule
