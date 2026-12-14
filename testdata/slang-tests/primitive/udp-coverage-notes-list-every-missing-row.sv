
primitive p(q, clock, j, k, preset, clear);
    output q; reg q;
    input clock, j, k, preset, clear;
    table
        0 0 0 0 1 : 0 : 1;
        f 0 0 0 1 : 0 : 0;
    endtable
endprimitive
