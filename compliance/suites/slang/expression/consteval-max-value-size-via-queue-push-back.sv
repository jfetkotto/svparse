
function automatic int foo;
    int q[$];
    for (int i = 0; i < 100; i++)
        q.push_back(i);
    return q[0];
endfunction
module m;
    localparam int i = foo();
endmodule
