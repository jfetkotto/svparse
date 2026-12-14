
module m;
    typedef struct { int a; int d[]; } st;
    st sst;
    task automatic t(ref static int r); r = 5; endtask
    initial begin
        automatic st ast;
        t(sst.a);
        t(ast.a);
        t(sst.d[0]);
    end
endmodule
