// lrm: 7.8.7
// expect: pass
// The checks run in simulation; a tool that only elaborates cannot fail them.
module m;
  int a [string];
  initial begin
    a["k"] = 1;
    if (!a.exists("k")) $error("exists");
    a["k"]++;
  end
endmodule
