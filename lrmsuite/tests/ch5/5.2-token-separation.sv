// lrm: 5.2 5.3
// expect: pass
// Tokens are separated by white space or by the end of the previous token;
// "a+ +b" and "a+-b" are two operators, and "a - - b" is not a decrement.
module m;
  int a = 5, b = 3, c;
  initial begin
    c = a+ +b;
    c = a+-b;
    c = a - - b;
    c = a-(-b);
    c = a+(+b);
  end
endmodule
