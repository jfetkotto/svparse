
module m;
    int a[];
    int x;
    initial begin
        a.map(1);   // too many args
        a.map();    // missing with clause
    end

    // null arr in map eval
    localparam int res1[] = a.map() with (item * 2);

    // null cv in map eval (arr is const, but iterExpr uses non-const x)
    localparam int arr[] = '{1, 2, 3};
    localparam int res2[] = arr.map() with (item + x);
endmodule
