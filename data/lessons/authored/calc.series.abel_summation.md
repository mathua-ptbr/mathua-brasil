# Soma por partes de Abel

## A identidade de soma

A soma por partes de Abel reescreve uma soma de produtos usando somas parciais. Com \(A_n = a_1 + \cdots + a_n\), a identidade é \(\sum_{n=1}^{N} a_n b_n = A_N b_N + \sum_{n=1}^{N-1} A_n (b_n - b_{n+1})\). Para \(a_n = 1\) e \(b_n = 1/n\) em \(N = 3\), ambos os lados dão \(1 + 0,5 + 0,3333 = 1,8333\).

## Aplicando-a a um produto

A identidade converte um produto em uma soma ponderada pela variação de \(b\). Para \(a_n = (-1)^{n-1}\), as somas parciais permanecem no par 0 e 1, enquanto \(b_n = 1/n\) decresce, de modo que a cauda é limitada por \(b_{N+1}\). Em \(N = 4\), a cauda \(1/5 - 1/6 + 1/7 - 1/8\) é igual a 0,0512, abaixo do limite 0,2.

## O teste de Dirichlet

Segue o teste de Dirichlet: somas parciais limitadas de \(a_n\) mais um \(b_n\) decrescente com limite zero dão convergência. A série \(\sum \sin(n)/n\) se qualifica, pois as somas parciais de \(\sin(n)\) nunca excedem \(1/\sin(1/2) \approx 2,086\). Os quatro primeiros termos somam 1,1539. O limite mantém finita toda soma parcial posterior.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
