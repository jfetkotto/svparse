// lrm: 6.19.1
// expect: error
// kind: semantic
// A member that follows one with an x or z value needs a value of its own.
module m;
  typedef enum logic [1:0] { U = 2'bx, V } e_t;
endmodule
