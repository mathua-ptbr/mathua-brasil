# Somas de convolução em tempo discreto

A convolução discreta combina uma sequência de entrada com a resposta ao impulso de um sistema para produzir a sequência de saída. Ela soma produtos sobre todos os deslocamentos inteiros e se reduz a aritmética finita quando ambas as sequências têm suporte finito. Compreender os intervalos de índices e as contagens de sobreposição evita erros de um a mais ou a menos ao calcular amostras manualmente.

## Definição

Para as sequências $x$ e $h$, a convolução discreta é $y[n]=(x*h)[n]=\sum_{k=-\infty}^{\infty}x[k]h[n-k]$ sempre que a série converge absolutamente. Para sequências causais, o limite inferior é $k=0$ e o limite superior é $k=n$. Quando $x$ tem suporte $0\le k\le N-1$ e $h$ tem suporte $0\le m\le M-1$, a saída tem suporte $0\le n\le N+M-2$ e comprimento $N+M-1$. A convolução é comutativa, associativa e distributiva em relação à adição.

## Somas de convolução de comprimento finito

Para sequências de dois pontos $x[0],x[1]$ e $h[0],h[1]$, a amostra $y[1]$ recebe apenas os pares com $k+(1-k)=1$, ou seja, $k=0$ e $k=1$. Assim, $y[1]=h[0]x[1]+h[1]x[0]$. Termos fora dos suportes de dois pontos contribuem com zero, de modo que a soma não se estende além desses índices, ainda que a fórmula esteja escrita sobre todos os inteiros.

## Convolução com sequências geométricas

Quando $x[n]=Sa^nu[n]$ e $h[n]=b^nu[n]$ com $a\neq b$, a saída no índice $n$ é uma soma geométrica finita $y[n]=S\sum_{k=0}^{n}a^kb^{n-k}=S(b^{n+1}-a^{n+1})/(b-a)$. O suporte causal de ambas as sequências mantém a soma finita para todo $n$. Razões iguais exigem o limite de raiz repetida $(n+1)a^n$ em vez disso.

## Contagem de sobreposição para sequências retangulares

Para sequências retangulares $x[n]=A$ em $0\le n\le N-1$ e $h[n]=B$ em $0\le n\le M-1$, a amostra de convolução $y[n]$ é $AB$ vezes o número de deslocamentos válidos $k$ que satisfazem tanto $0\le k\le N-1$ quanto $0\le n-k\le M-1$. A contagem é $\max(0,\min(n,N-1)-\max(0,n-(M-1))+1)$. Essa forma de sobreposição triangular ou trapezoidal explica por que a convolução de retângulos produz uma rampa linear por partes e um patamar.

## Dedução

Comece pela definição de convolução e substitua os suportes de $x$ e $h$. A condição $0\le k\le N-1$ limita o lado inferior e $0\le n-k\le M-1$ limita o lado superior. A interseção dos dois intervalos inteiros fornece a contagem de sobreposição. Para o par geométrico, coloque $b^n$ em evidência na soma para obter $\sum_{k=0}^{n}(a/b)^k$ e aplique a fórmula da série de razão.

## Exemplo resolvido

Tome $h[0]=3$, $h[1]=-2$, $x[0]=4$ e $x[1]=5$. Em $n=1$, $y[1]=h[0]x[1]+h[1]x[0]=3(5)+(-2)(4)=15-8=7$. Para $x[n]=2^nu[n]$ e $h[n]=3^nu[n]$, em $n=2$ a soma é $3^2+2\times3+2^2=9+6+4=19$, o que confere com $(3^3-2^3)/(3-2)=19$. Para as sequências retangulares $x[n]=2$ em $0\le n\le3$ e $h[n]=3$ em $0\le n\le2$, em $n=3$ os deslocamentos válidos são $k=1,2,3$, três termos, logo $y[3]=2\times3\times3=18$.

## Contraexemplo

A convolução não é multiplicação ponto a ponto. Com $x=[1,1]$ e $h=[1,1]$, a multiplicação ponto a ponto dá $[1,1]$, enquanto a convolução dá $y[0]=1$, $y[1]=1\times1+1\times1=2$ e $y[2]=1$, de modo que a sequência é $[1,2,1]$. Usar o produto ponto a ponto deixaria de capturar completamente o termo de sobreposição no índice um.

### Erro comum

O erro usual é esquecer qual sequência é invertida e deslocada, ou omitir os termos de fronteira em que apenas uma sequência se sobrepõe. Quando $n$ é pequeno, índices negativos em $h[n-k]$ caem fora do suporte e contribuem com zero. Escrever o intervalo admissível para $k$ antes de somar evita ambos os erros.

## Conceitos relacionados

Esta aula se apoia em Linearidade, invariância no tempo e memória. Ela prepara para Integrais de convolução em tempo contínuo, Equações de diferenças lineares com coeficientes constantes e Transformada discreta de Fourier e convolução circular.
