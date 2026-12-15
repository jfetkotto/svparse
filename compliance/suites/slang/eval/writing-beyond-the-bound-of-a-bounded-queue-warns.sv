
module top;
    typedef int bq_t[$:1];
    typedef int fa_t[3];
    localparam fa_t FA = '{1, 2, 3};

    localparam bq_t P1 = '{1, 2, 3};
    localparam bq_t P2 = '{3{1}};
    localparam bq_t P3 = {1, 2, 3};
    localparam bq_t P4 = bq_t'(FA);
    int q[$:1] = '{1, 2, 3};

    function automatic int f(bit front);
        bq_t x = '{1, 2};
        if (front)
            x.push_front(0);
        else
            x.insert(1, 5);
        return x.size();
    endfunction
    localparam int F1 = f(1);
    localparam int F2 = f(0);

    localparam bq_t OK1 = '{1, 2};
    localparam bq_t OK2 = {1};
    int r[$:1];
    initial r.push_back(3);

    // Concatenations that aren't constant evaluated are checked when bound.
    int x[2] = '{5, 6};
    int c1[$:1] = {1, 2, 3};
    initial r = {x, 1};
    initial r = {x};
    initial r = {x, r};
endmodule
