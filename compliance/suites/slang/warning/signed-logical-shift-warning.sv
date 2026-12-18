
// Should warn: logical shift of signed variable
function automatic int f1(int i);
    return i >> 5;
endfunction

// Should NOT warn: signed but known non-negative constant
function automatic int f2();
    return 42 >> 1;
endfunction

// Should NOT warn: unsigned variable
function automatic int unsigned f3(int unsigned i);
    return i >> 5;
endfunction
