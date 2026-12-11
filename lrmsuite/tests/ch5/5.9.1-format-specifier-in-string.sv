// lrm: 5.9.1 21.2.1
// expect: pass
// "%" is an ordinary character in a string; "%%" is the format escape for it.
module m;
  string s = "100%";
  string t = "50%%";
  initial $display("%d%% of %s", 5, s);
endmodule
