
module m #(parameter foo);
    typedef enum logic[foo-1:0] { A, B } et;
    int i = A;
endmodule
