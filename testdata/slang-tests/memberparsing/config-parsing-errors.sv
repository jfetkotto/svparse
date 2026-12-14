
config cfg;
    localparam S = (3 + 2);
    design;
    default liblist a;
    instance foo.bar use #() : config;
    default liblist b;
    instance foo.bar use #(3, 4);
    cell foo.bar liblist l;
endconfig
