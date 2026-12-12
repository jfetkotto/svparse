// lrm: 8.26.1 8.26
// expect: pass
// An interface class holds pure virtual methods, typedefs and parameters, and
// may extend several interface classes.
interface class IPut #(type T = int);
  typedef T item_t;
  pure virtual function void put(T v);
endclass
interface class IGet #(type U = int);
  pure virtual function U get();
endclass
interface class IBoth extends IPut #(int), IGet #(int);
endclass
