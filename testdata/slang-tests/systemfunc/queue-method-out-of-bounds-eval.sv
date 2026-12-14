
module m;
    function automatic int f_insert();
        automatic int q[$] = '{1, 2, 3};
        q.insert(5, 42);  // index 5 out of bounds (size 3, max insert is 3)
        return 0;
    endfunction

    function automatic int f_delete();
        automatic int q[$] = '{1, 2, 3};
        q.delete(5);  // index 5 out of bounds (size 3)
        return 0;
    endfunction

    localparam int p1 = f_insert();
    localparam int p2 = f_delete();
endmodule
