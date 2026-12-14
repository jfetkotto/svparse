
module m;
    logic [8*20:1] fn = "out.txt";
    logic [8:1] mode = "w";
    logic [8*3:1] plus = "foo";
    string s = "x";
    real r;
    integer fd, fd2, p;
    initial begin
        fd = $fopen(fn);
        fd2 = $fopen("out2.txt", mode);
        p = $test$plusargs(plus);
        fd = $fopen(s, "r");
        $dumpfile(fn);
        fd = $fopen(r);
    end
endmodule
