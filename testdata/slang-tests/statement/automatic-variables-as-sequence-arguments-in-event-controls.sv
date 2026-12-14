
module m;
    logic clk, s;
    int arr[4];
    sequence sqa(x); @(posedge clk) x; endsequence
    sequence sqb(x, y); @(posedge clk) x ##1 y; endsequence

    initial begin automatic logic x; @(sqa(x)); end
    task automatic t1(logic y); @(sqa(y) or posedge clk); endtask
    initial for (int j = 0; j < 1; j++) @(sqb(s, j[0]));

    task automatic t2(logic y);
        static logic z;
        @(sqa(z));
        @(sqa(arr.or() with (item > 0)));
    endtask
    initial @(sqa(s));
endmodule
