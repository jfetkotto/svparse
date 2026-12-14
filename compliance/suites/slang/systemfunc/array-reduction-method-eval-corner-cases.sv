
module m;
    // Empty array with with-clause: returns zero of iterExpr type
    localparam int empty[] = '{};
    localparam int p1 = empty.sum() with (item * 2);

    // Non-const var used in iterExpr: eval returns null
    int x;
    localparam int arr[] = '{1, 2, 3};
    localparam int p2 = arr.sum() with (item + x);
endmodule
