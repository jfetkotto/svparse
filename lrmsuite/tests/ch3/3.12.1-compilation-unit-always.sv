// lrm: 3.12.1
// expect: error
// kind: syntax
// A procedure is not allowed in the compilation unit scope.
int x;
always @(x) ;
module m; endmodule
