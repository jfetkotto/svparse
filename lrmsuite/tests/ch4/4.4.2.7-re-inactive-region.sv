// lrm: 4.4.2.7
// expect: pass
// A #0 delay in program code suspends it to the Re-Inactive region.
program p;
  int n;
  initial begin
    n = 1;
    #0 n = 2;
  end
endprogram
