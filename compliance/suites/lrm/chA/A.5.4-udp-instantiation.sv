// lrm: A.5.4
// expect: pass
// A UDP instance takes a strength, a delay and an array range.
primitive inv (output y, input a); table 0 : 1; 1 : 0; endtable endprimitive
module m;
  wire y, a;
  wire [1:0] yv, av;
  inv u1 (y, a);
  inv (strong0, strong1) #1 u2 (y, a);
  inv u3 [1:0] (yv, av);
  inv (y, a);
endmodule
