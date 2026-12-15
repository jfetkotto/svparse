
module m;
  typedef struct packed {
    int width;
  } t_config;

  parameter t_config Config = '{ width: 4 };
  parameter bit Compare = Config.width > -1;
endmodule
