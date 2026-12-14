
module m;
    function automatic int f();
        int q[$] = {10, 20, 30};
        real r = 1.5;
        longint big = 64'h1_0000_0000;
        q.insert(r, 99);   // index 2: {10, 20, 99, 30}
        q.insert(big, 5);  // truncated to index 0: {5, 10, 20, 99, 30}
        q.delete(r);       // index 2: {5, 10, 99, 30}
        return q[0] * 1000 + q[2] * 10 + q.size();
    endfunction

    localparam int p = f();
endmodule
