
function f1(int i);
    return (i >>> 31) == '1;
endfunction

function automatic int f2(int i);
    int unsigned j;
    j += (i + 31);
    return j;
endfunction
