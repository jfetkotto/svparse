// lrm: A.2.2.2
// expect: error
// kind: syntax
// error-line: 7
primitive inv(output y, input i); table 0:1; 1:0; endtable endprimitive
module m; wire a,b;
  inv (weak0,large) u(a,b);
endmodule
