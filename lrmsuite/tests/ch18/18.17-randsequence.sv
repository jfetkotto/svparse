// lrm: 18.17 18.17.1 18.17.2 18.17.3 18.17.4 18.17.5 18.17.6 18.17.7
// expect: pass
module m;
  int n, flag;
  initial begin
    randsequence (main)
      main : first second third;
      first : add | dec;
      second : repeat (3) add;
      third : { n = 0; } ;
      add : { n++; };
      dec : { n--; } := 2;
    endsequence
  end
  initial randsequence ()
    main : a | b;
    a : { n = 1; };
    b : { n = 2; };
  endsequence
  initial randsequence (s)
    s : if (flag) a else b;
    a : { n = 1; };
    b : { n = 2; };
  endsequence
  initial randsequence (s)
    s : case (flag) 0: a; 1, 2: b; default: a; endcase;
    a : { n = 1; };
    b : { n = 2; };
  endsequence
  initial randsequence (s)
    s : rand join a b;
    a : { n = 1; };
    b : { n = 2; };
  endsequence
  initial randsequence (s)
    s : rand join (0.5) a b c;
    a : { n = 1; }; b : { n = 2; }; c : { n = 3; };
  endsequence
  initial randsequence (s)
    s : a { if (n) break; } b;
    a : { n = 1; };
    b : { n = 2; return; };
  endsequence
  initial randsequence (s)
    s : a(5) ;
    a(int x) : { n = x; };
  endsequence
endmodule
