
event a, b, c;
task t; endtask
function f;
    int i;
    i = #1 3;
    @(posedge i) i = 1;
    fork
        static int j = i;
        i++;
    join_any
    wait (i != 0) i = 1;
    wait_order(a, b, c);
    t();
endfunction

function g;
    int i;
    begin
        static int j = i;
        t();
    end
    fork
        begin
            int q;
    	    t();    // this is ok inside a fork-join_none
        end
        fork
            static int z = i;
            z++;
            t();
        join_any
        t();
    join_none
endfunction
