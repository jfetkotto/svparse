
function automatic foo(ref int a, ref static int b);
    fork
        automatic int k = a;
        begin : foo
            $display(a);
            $display(b);
        end
    join_none
endfunction
