// lrm: 6.16 6.16.1 6.16.2 6.16.3 6.16.4 6.16.5 6.16.6 6.16.7 6.16.8
// expect: pass
module m;
  string s = "Hello", t;
  int n;
  byte c;
  initial begin
    n = s.len();
    s.putc(0, "J");
    c = s.getc(1);
    t = s.toupper();
    t = s.tolower();
    n = s.compare("Jello");
    n = s.icompare("JELLO");
    t = s.substr(1, 3);
  end
endmodule
