# Transformada Z e regiões de convergência discretas

A transformada Z estende a DTFT para $z$ complexo e transforma equações de diferenças de coeficientes constantes em expressões algébricas racionais. Sua região de convergência é um anel ou o exterior ou interior de um círculo determinado pelo suporte do sinal. Calcular a transformada Z em um ponto exige que esse ponto esteja dentro da região de convergência.

## Definição

Para uma sequência $x[n]$, a transformada Z bilateral é $X(z)=\sum_{n=-\infty}^{\infty}x[n]z^{-n}$ para $z$ complexo onde a série converge absolutamente. A região de convergência é um anel aberto $r_1<|z|<r_2$, podendo estender-se até zero ou infinito. A sequência geométrica causal $x[n]=Ar^nu[n]$ com $|r|$ finito tem $X(z)=Az/(z-r)=A/(1-rz^{-1})$ em $|z|>|r|$. Uma sequência finita é inteira em $z^{-1}$ exceto possivelmente em $z=0$, e sua região é todo o plano menos a origem.

## Sequências geométricas causais e RDC

Para $|z|>|r|$, a transformada Z de $Ar^nu[n]$ é a soma geométrica $A/(1-rz^{-1})=Az/(z-r)$. Calcular em um $z_0$ real com $|z_0|>|r|$ fornece $Az_0/(z_0-r)$. O polo em $z=r$ fica dentro da fronteira da região; valores com $|z|\le|r|$ fazem a série divergir, a menos que $r=0$.

## Sequências finitas em um ponto

Uma sequência finita igual a $A$ em $0\le n\le N-1$ tem transformada $X(z)=A(1-z^{-N})/(1-z^{-1})$ para $z\neq1$, com valor $AN$ em $z=1$. Em um ponto especificado $z_0\neq1$ o valor é $A(1-z_0^{-N})/(1-z_0^{-1})$. Como a soma tem finitos termos, a convergência é garantida para todo $z_0\neq0$; o aparente polo em $z=1$ é removível.

## Propriedade de atraso e suporte finito

Multiplicar uma sequência por $z^{-n_0}$ a atrasa em $n_0$ amostras: se $x[n]\leftrightarrow X(z)$ então $x[n-n_0]\leftrightarrow z^{-n_0}X(z)$. Para uma sequência finita $x[n]=A\delta[n-1]+B\delta[n-2]$, a transformada é $Az^{-1}+Bz^{-2}$, que calculada em $z=z_0$ dá $A/z_0+B/z_0^2$. Os atrasos, portanto, criam potências negativas de $z$ sem alterar as magnitudes no domínio do tempo.

## Dedução

Comece pela série definidora para $Ar^nu[n]$: $X(z)=\sum_{n=0}^{\infty}A(rz^{-1})^n$. A razão $|r/z|$ é menor que um precisamente quando $|z|>|r|$, resultando em $A/(1-rz^{-1})=Az/(z-r)$. Para a sequência constante finita, some $A\sum_{n=0}^{N-1}(z^{-1})^n$ como uma série geométrica finita para obter $A(1-z^{-N})/(1-z^{-1})$, com o limite de valor removível $AN$ em $z=1$. Para um impulso atrasado, $\delta[n-n_0]$ contribui com $z^{-n_0}$ diretamente da definição.

## Exemplo resolvido

Para $x[n]=6(0,5)^nu[n]$ e $z=3$, o valor da transformada é $6\times3/(3-0,5)=18/2,5=7,20$. Para uma sequência de comprimento quatro igual a 3 em $0\le n\le3$ com $z=2$, o valor é $3(1-2^{-4})/(1-1/2)=3(15/16)/(1/2)=45/8\approx5,63$. Para $x[n]=5\delta[n-1]-2\delta[n-2]$ com $z=2$, $X(2)=5/2-2/4=2,50-0,50=2,00$.

## Contraexemplo

A sequência causal $x[n]=6(0,5)^nu[n]$ tem região $|z|>0,5$. Calcular sua transformada racional $6z/(z-0,5)$ em $z=0,25$ fornece o número finito $-6$, mas a série definidora $\sum 6(0,5)^n(0,25)^{-n}=\sum 6\cdot2^n$ diverge. Um valor algébrico finito fora da região de convergência não representa a transformada dessa sequência.

### Erro comum

O principal erro é enunciar a transformada sem sua região de convergência ou confundir a variável $z$ com $z^{-1}$ na propriedade de atraso. Lembre-se de que uma sequência finita é inteira exceto na origem, uma sequência infinita causal tem região exterior e uma sequência anticausal tem região interior. Verifique também a singularidade removível em $z=1$ para a fórmula da soma finita.

## Conceitos relacionados

Esta lição baseia-se em Transformada de Fourier de tempo discreto e periodicidade espectral e em Equações de diferenças lineares de coeficientes constantes. Ela prepara para Transformada Z inversa via frações parciais e resíduos, Polos, zeros e resposta em frequência geométrica e Filtros digitais FIR de fase linear.
