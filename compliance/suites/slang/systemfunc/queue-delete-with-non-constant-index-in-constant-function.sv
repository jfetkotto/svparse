
module m;
    function automatic int f();
        int q[$] = {1, 2, 3};
        q.delete($urandom);
        return q.size();
    endfunction

    localparam int p = f();
endmodule
