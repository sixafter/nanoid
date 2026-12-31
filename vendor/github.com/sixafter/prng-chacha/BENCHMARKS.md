# Performance Benchmarks

## Raw Random Byte Generation

These `prng.Reader` benchmarks demonstrate the package's focus on minimizing latency, memory usage, and allocation overhead, making it suitable for high-performance applications.

**Note:** As of v1.24.1, each goroutine in the `ReadConcurrent` and `ReadConcurrentVariableSizes` benchmarks reads into its own buffer. Earlier releases shared one buffer between all goroutines, so those results also measured cores competing for that buffer and are not comparable with the results below.

<details>
  <summary>Expand to see results</summary>

```shell
make bench
go test -bench='^BenchmarkPRNG_' -run=^$ -benchmem -memprofile=mem.out -cpuprofile=cpu.out .
goos: darwin
goarch: arm64
pkg: github.com/sixafter/prng-chacha
cpu: Apple M5 Max
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G2-18 	1000000000	         0.3999 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G4-18 	1000000000	         0.4001 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G8-18 	1000000000	         0.4049 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G16-18         	1000000000	         0.4366 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G32-18         	1000000000	         0.4254 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G64-18         	1000000000	         0.3935 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_Concurrent_SyncPool_Baseline/G128-18        	1000000000	         0.3790 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_8Bytes-18            	54844188	        21.29 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_16Bytes-18           	43609339	        27.51 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_21Bytes-18           	38443465	        31.04 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_32Bytes-18           	30476125	        39.31 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_64Bytes-18           	19360315	        61.71 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_100Bytes-18          	13605307	        88.37 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_256Bytes-18          	 7752937	       151.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_512Bytes-18          	 4284344	       280.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_1000Bytes-18         	 2157690	       557.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_4096Bytes-18         	  574768	      2086 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSerial/Serial_Read_16384Bytes-18        	  144084	      8274 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_2Goroutines-18         	579236306	         2.080 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_4Goroutines-18         	626799056	         1.982 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_8Goroutines-18         	629632884	         1.985 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_16Goroutines-18        	639397261	         1.993 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_32Goroutines-18        	649942532	         1.975 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_64Goroutines-18        	611309220	         1.964 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16Bytes_128Goroutines-18       	601358694	         1.909 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_2Goroutines-18         	513833724	         2.424 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_4Goroutines-18         	541473483	         2.277 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_8Goroutines-18         	542943942	         2.290 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_16Goroutines-18        	525247153	         2.363 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_32Goroutines-18        	542970250	         2.231 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_64Goroutines-18        	550078852	         2.206 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_21Bytes_128Goroutines-18       	534719942	         2.262 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_2Goroutines-18         	410849038	         3.007 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_4Goroutines-18         	404744846	         3.005 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_8Goroutines-18         	432652266	         2.890 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_16Goroutines-18        	408731758	         2.804 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_32Goroutines-18        	439321802	         2.809 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_64Goroutines-18        	438245101	         2.742 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_32Bytes_128Goroutines-18       	435639681	         2.963 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_2Goroutines-18         	246434422	         4.714 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_4Goroutines-18         	270504270	         4.472 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_8Goroutines-18         	260205380	         4.347 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_16Goroutines-18        	284023976	         4.270 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_32Goroutines-18        	276109852	         4.308 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_64Goroutines-18        	284973382	         4.264 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_64Bytes_128Goroutines-18       	280823389	         4.268 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_2Goroutines-18        	183241356	         6.334 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_4Goroutines-18        	185372762	         6.670 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_8Goroutines-18        	196851362	         6.157 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_16Goroutines-18       	200220088	         6.029 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_32Goroutines-18       	200416168	         6.120 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_64Goroutines-18       	181507213	         6.152 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_100Bytes_128Goroutines-18      	198148808	         6.323 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_2Goroutines-18        	113885145	        10.06 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_4Goroutines-18        	100000000	        10.27 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_8Goroutines-18        	125382181	         9.492 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_16Goroutines-18       	124807078	         9.761 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_32Goroutines-18       	126416944	         9.736 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_64Goroutines-18       	125416491	         9.370 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_256Bytes_128Goroutines-18      	124796998	         9.484 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_2Goroutines-18        	65297238	        18.18 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_4Goroutines-18        	67019917	        17.91 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_8Goroutines-18        	68069174	        18.15 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_16Goroutines-18       	64533476	        17.64 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_32Goroutines-18       	67933016	        17.83 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_64Goroutines-18       	68382886	        17.64 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_512Bytes_128Goroutines-18      	64819900	        17.88 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_2Goroutines-18       	31156994	        36.77 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_4Goroutines-18       	32040370	        36.48 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_8Goroutines-18       	32590502	        36.01 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_16Goroutines-18      	33058572	        36.44 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_32Goroutines-18      	32888275	        35.68 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_64Goroutines-18      	31390089	        35.99 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_1000Bytes_128Goroutines-18     	28042214	        37.05 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_2Goroutines-18       	 9172765	       130.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_4Goroutines-18       	 8905333	       130.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_8Goroutines-18       	 9191398	       130.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_16Goroutines-18      	 8800753	       130.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_32Goroutines-18      	 9082044	       132.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_64Goroutines-18      	 9048684	       132.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_4096Bytes_128Goroutines-18     	 8861617	       136.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_2Goroutines-18      	 2233230	       525.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_4Goroutines-18      	 2276096	       533.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_8Goroutines-18      	 2296802	       531.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_16Goroutines-18     	 2223093	       530.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_32Goroutines-18     	 2286804	       522.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_64Goroutines-18     	 2328334	       525.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrent/Concurrent_Read_16384Bytes_128Goroutines-18    	 2176848	       513.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSequentialLargeSizes/Serial_Read_Large_4096Bytes-18       	  568464	      2089 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSequentialLargeSizes/Serial_Read_Large_10000Bytes-18      	  233976	      5124 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSequentialLargeSizes/Serial_Read_Large_16384Bytes-18      	  144019	      8317 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadSequentialLargeSizes/Serial_Read_Large_65536Bytes-18      	   36190	     33139 ns/op	       1 B/op	       0 allocs/op
BenchmarkPRNG_ReadSequentialLargeSizes/Serial_Read_Large_1048576Bytes-18    	    2256	    529924 ns/op	      26 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_2Goroutines-18         	 6631160	       182.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_4Goroutines-18         	 6696370	       181.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_8Goroutines-18         	 6787280	       182.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_16Goroutines-18        	 6316807	       180.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_32Goroutines-18        	 6545412	       179.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_64Goroutines-18        	 6574137	       178.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_4096Bytes_128Goroutines-18       	 6829702	       180.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_2Goroutines-18        	 2928270	       404.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_4Goroutines-18        	 2861484	       404.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_8Goroutines-18        	 3003301	       401.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_16Goroutines-18       	 3026748	       398.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_32Goroutines-18       	 3015222	       399.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_64Goroutines-18       	 2887416	       404.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_10000Bytes_128Goroutines-18      	 3037562	       400.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_2Goroutines-18        	 1732101	       668.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_4Goroutines-18        	 1848987	       659.0 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_8Goroutines-18        	 1846968	       650.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_16Goroutines-18       	 1820809	       663.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_32Goroutines-18       	 1792419	       676.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_64Goroutines-18       	 1833418	       679.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_16384Bytes_128Goroutines-18      	 1791956	       653.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_2Goroutines-18        	  542520	      2096 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_4Goroutines-18        	  567879	      2099 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_8Goroutines-18        	  555639	      2096 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_16Goroutines-18       	  560430	      2108 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_32Goroutines-18       	  542216	      2182 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_64Goroutines-18       	  478110	      2142 ns/op	       1 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_65536Bytes_128Goroutines-18      	  565600	      2177 ns/op	       1 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_2Goroutines-18      	   33326	     33088 ns/op	       3 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_4Goroutines-18      	   34792	     33505 ns/op	       3 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_8Goroutines-18      	   35376	     32848 ns/op	       5 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_16Goroutines-18     	   36176	     33725 ns/op	       6 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_32Goroutines-18     	   36160	     33746 ns/op	       7 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_64Goroutines-18     	   35856	     33701 ns/op	      14 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentLargeSizes/Concurrent_Read_Large_1048576Bytes_128Goroutines-18    	   32976	     34642 ns/op	      17 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_8Bytes-18                                	51024204	        21.50 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_16Bytes-18                               	43701849	        27.37 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_21Bytes-18                               	38468523	        31.03 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_24Bytes-18                               	35631127	        33.49 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_32Bytes-18                               	30487256	        39.30 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_48Bytes-18                               	23586025	        50.81 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_64Bytes-18                               	19569817	        61.26 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_128Bytes-18                              	11881452	       101.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_256Bytes-18                              	 7916119	       151.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_512Bytes-18                              	 4290918	       279.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_1024Bytes-18                             	 2226084	       538.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_2048Bytes-18                             	 1000000	      1054 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadVariableSizes/Serial_Read_Variable_4096Bytes-18                             	  574934	      2089 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_2Goroutines-18      	734706994	         1.527 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_4Goroutines-18      	816059600	         1.592 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_8Goroutines-18      	782705041	         1.648 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_16Goroutines-18     	683946120	         1.708 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_32Goroutines-18     	707635310	         1.674 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_64Goroutines-18     	747972876	         1.642 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_8Bytes_128Goroutines-18    	753491372	         1.652 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_2Goroutines-18     	550465974	         2.196 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_4Goroutines-18     	577354704	         2.177 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_8Goroutines-18     	576826477	         2.141 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_16Goroutines-18    	568554775	         2.073 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_32Goroutines-18    	588400178	         2.094 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_64Goroutines-18    	596553904	         2.044 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_16Bytes_128Goroutines-18   	598173327	         2.057 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_2Goroutines-18     	495851034	         2.458 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_4Goroutines-18     	502754587	         2.455 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_8Goroutines-18     	512959346	         2.359 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_16Goroutines-18    	525757651	         2.334 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_32Goroutines-18    	520860273	         2.731 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_64Goroutines-18    	461452234	         2.619 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_21Bytes_128Goroutines-18   	471332122	         2.361 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_2Goroutines-18     	468725356	         2.594 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_4Goroutines-18     	476931343	         2.661 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_8Goroutines-18     	462941158	         2.591 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_16Goroutines-18    	466351899	         2.552 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_32Goroutines-18    	487043377	         2.544 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_64Goroutines-18    	455147360	         2.490 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_24Bytes_128Goroutines-18   	473211153	         2.428 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_2Goroutines-18     	410883152	         2.949 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_4Goroutines-18     	412784864	         3.013 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_8Goroutines-18     	392132406	         2.868 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_16Goroutines-18    	420304990	         2.888 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_32Goroutines-18    	421388755	         2.808 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_64Goroutines-18    	431590635	         2.842 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_32Bytes_128Goroutines-18   	430875264	         2.869 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_2Goroutines-18     	318639691	         3.812 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_4Goroutines-18     	306163322	         3.790 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_8Goroutines-18     	327240820	         3.663 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_16Goroutines-18    	309554096	         3.625 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_32Goroutines-18    	328895640	         3.614 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_64Goroutines-18    	336373580	         3.613 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_48Bytes_128Goroutines-18   	323863984	         3.652 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_2Goroutines-18     	269670900	         4.529 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_4Goroutines-18     	260631667	         4.409 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_8Goroutines-18     	280284032	         4.473 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_16Goroutines-18    	267661698	         4.304 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_32Goroutines-18    	283069077	         4.310 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_64Goroutines-18    	278567131	         4.353 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_64Bytes_128Goroutines-18   	272207912	         4.395 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_2Goroutines-18    	159841099	         7.234 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_4Goroutines-18    	171723106	         7.190 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_8Goroutines-18    	168685947	         6.996 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_16Goroutines-18   	168237840	         6.997 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_32Goroutines-18   	169946666	         7.053 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_64Goroutines-18   	164308093	         7.153 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_128Bytes_128Goroutines-18  	166707464	         7.198 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_2Goroutines-18    	123330979	         9.579 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_4Goroutines-18    	122047250	         9.614 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_8Goroutines-18    	124327788	         9.885 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_16Goroutines-18   	125658523	         9.664 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_32Goroutines-18   	127248734	         9.353 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_64Goroutines-18   	129334124	         9.376 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_256Bytes_128Goroutines-18  	129183747	         9.455 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_2Goroutines-18    	66137714	        18.18 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_4Goroutines-18    	67980075	        17.81 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_8Goroutines-18    	66694299	        17.97 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_16Goroutines-18   	61956268	        17.67 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_32Goroutines-18   	66465574	        17.93 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_64Goroutines-18   	62984133	        17.40 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_512Bytes_128Goroutines-18  	67065016	        17.41 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_2Goroutines-18   	35493069	        34.30 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_4Goroutines-18   	35065375	        34.46 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_8Goroutines-18   	34836841	        33.90 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_16Goroutines-18  	34104230	        33.27 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_32Goroutines-18  	35247768	        33.62 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_64Goroutines-18  	34444404	        33.07 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_1024Bytes_128Goroutines-18 	34937760	        36.48 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_2Goroutines-18   	15701017	        69.22 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_4Goroutines-18   	15675285	        71.30 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_8Goroutines-18   	17646236	        68.61 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_16Goroutines-18  	17324235	        66.82 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_32Goroutines-18  	18353791	        65.94 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_64Goroutines-18  	17431144	        66.53 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_2048Bytes_128Goroutines-18 	16872158	        65.46 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_2Goroutines-18   	 8937384	       131.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_4Goroutines-18   	 8477946	       130.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_8Goroutines-18   	 8991834	       131.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_16Goroutines-18  	 9174591	       135.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_32Goroutines-18  	 8778282	       132.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_64Goroutines-18  	 9230774	       130.1 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadConcurrentVariableSizes/Concurrent_Read_Variable_4096Bytes_128Goroutines-18 	 8886746	       131.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Serial_Read_Extreme_10485760Bytes-18                           	     225	   5313251 ns/op	     299 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_2Goroutines-18           	    3242	    333516 ns/op	      94 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_4Goroutines-18           	    3685	    335237 ns/op	      85 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_8Goroutines-18           	    3484	    332809 ns/op	     100 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_16Goroutines-18          	    3146	    326191 ns/op	     126 B/op	       0 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_32Goroutines-18          	    3283	    332492 ns/op	     129 B/op	       1 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_64Goroutines-18          	    3229	    330880 ns/op	     151 B/op	       1 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_10485760Bytes_128Goroutines-18         	    3264	    327637 ns/op	     180 B/op	       2 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Serial_Read_Extreme_52428800Bytes-18                           	      44	  26667912 ns/op	    1189 B/op	       1 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_2Goroutines-18           	     711	   1667105 ns/op	     302 B/op	       1 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_4Goroutines-18           	     606	   1770314 ns/op	     358 B/op	       2 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_8Goroutines-18           	     584	   1742092 ns/op	     415 B/op	       2 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_16Goroutines-18          	     568	   1784209 ns/op	     416 B/op	       3 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_32Goroutines-18          	     699	   1662491 ns/op	     561 B/op	       4 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_64Goroutines-18          	     724	   1703726 ns/op	     780 B/op	       7 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_52428800Bytes_128Goroutines-18         	     607	   1676584 ns/op	    1126 B/op	      13 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Serial_Read_Extreme_104857600Bytes-18                          	      21	  53019792 ns/op	    2182 B/op	       3 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_2Goroutines-18          	     333	   3434622 ns/op	     498 B/op	       2 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_4Goroutines-18          	     358	   3360800 ns/op	     545 B/op	       3 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_8Goroutines-18          	     356	   3293724 ns/op	     557 B/op	       3 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_16Goroutines-18         	     349	   3345627 ns/op	     664 B/op	       5 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_32Goroutines-18         	     350	   3417655 ns/op	     861 B/op	       7 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_64Goroutines-18         	     344	   3391275 ns/op	    1005 B/op	      10 allocs/op
BenchmarkPRNG_ReadExtremeSizes/Concurrent_Read_Extreme_104857600Bytes_128Goroutines-18        	     357	   3438112 ns/op	    1247 B/op	      17 allocs/op
PASS
ok  	github.com/sixafter/prng-chacha	379.997s
```
</details>

## UUID Generation

Here's a summary of the benchmark results comparing the default random reader for Google's [UUID](https://pkg.go.dev/github.com/google/uuid) package and the CSPRNG-based UUID generation:

| Benchmark Scenario                         | Default ns/op | CSPRNG ns/op | % Faster (ns/op) | Default B/op | CSPRNG B/op | Default allocs/op | CSPRNG allocs/op |
|--------------------------------------------|--------------:|-------------:|-----------------:|-------------:|------------:|------------------:|-----------------:|
| v4 Serial                                  |         189.2 |        37.80 |            80.0% |           16 |          16 |                 1 |                1 |
| v4 Parallel                                |         477.6 |        7.688 |            98.4% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (2 goroutines)               |         424.6 |        19.46 |            95.4% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (4 goroutines)               |         484.5 |        10.97 |            97.7% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (8 goroutines)               |         513.8 |        7.876 |            98.5% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (16 goroutines)              |         450.4 |        6.334 |            98.6% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (32 goroutines)              |         560.9 |        6.290 |            98.9% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (64 goroutines)              |         567.2 |        6.387 |            98.9% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (128 goroutines)             |         556.0 |        6.038 |            98.9% |           16 |          16 |                 1 |                1 |
| v4 Concurrent (256 goroutines)             |         568.0 |        6.195 |            98.9% |           16 |          16 |                 1 |                1 |

<details>
  <summary>Expand to see results</summary>

```shell
make bench-uuid
go test -bench='^BenchmarkUUID_' -run=^$ -benchmem -memprofile=mem.out -cpuprofile=cpu.out .
goos: darwin
goarch: arm64
pkg: github.com/sixafter/prng-chacha
cpu: Apple M5 Max
BenchmarkUUID_v4_Default_Serial-18        	 6358585	       189.2 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Parallel-18      	 2529046	       477.6 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_2-18         	 2720834	       424.6 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_4-18         	 2455224	       484.5 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_8-18         	 2334930	       513.8 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_16-18        	 2596540	       450.4 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_32-18        	 2134951	       560.9 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_64-18        	 2096728	       567.2 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_128-18       	 2109837	       556.0 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_Default_Concurrent/Goroutines_256-18       	 2194136	       568.0 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Serial-18                           	31487349	        37.80 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Parallel-18                         	149199597	         7.688 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_2-18          	60533322	        19.46 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_4-18          	100000000	        10.97 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_8-18          	148636706	         7.876 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_16-18         	185881438	         6.334 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_32-18         	189511772	         6.290 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_64-18         	194194344	         6.387 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_128-18        	193227573	         6.038 ns/op	      16 B/op	       1 allocs/op
BenchmarkUUID_v4_CSPRNG_Concurrent/Goroutines_256-18        	193015233	         6.195 ns/op	      16 B/op	       1 allocs/op
PASS
ok  	github.com/sixafter/prng-chacha	33.502s
```
</details>
