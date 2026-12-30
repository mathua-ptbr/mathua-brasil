# Classe (a,b,0) e recursão de Panjer para sinistros agregados

A recursão de Panjer calcula exatamente a distribuição de sinistros agregados para distribuições de frequência da classe \((a,b,0)\), incluindo Poisson, binomial e binomial negativa. A recursão expressa a probabilidade de que os sinistros agregados sejam iguais a \(k\) em termos das probabilidades agregadas de ordem inferior e das probabilidades de severidade. É o algoritmo exato padrão para distribuições compostas antes de recorrer à simulação ou a aproximações normais.

## Recursão de Panjer com frequência Poisson e severidade de dois pontos

A classe de frequência \((a,b,0)\) satisfaz \(p_n=(a+b/n)p_{n-1}\) para \(n\ge1\), com \(p_0\) fixado pela normalização. A frequência Poisson tem \(a=0\), \(b=\lambda\) e \(p_0=e^{-\lambda}\). Para o agregado \(S\) com probabilidades de severidade \(f_j\) para sinistros inteiros positivos e sem massa em zero, a recursão de Panjer é \(P(S=0)=p_0\) e \(P(S=k)=\sum_{j=1}^k(a+bj/k)f_jP(S=k-j)\) para \(k\ge1\). Para frequência Poisson e severidade de dois pontos assumindo 1 com probabilidade \(f_1\) e 2 com probabilidade \(1-f_1\), isso dá \(P(S=0)=e^{-\lambda}\), \(P(S=1)=\lambda f_1P(S=0)\) e \(P(S=2)=(\lambda/2)f_1P(S=1)+\lambda(1-f_1)P(S=0)\). Com \(\lambda=2\) e \(f_1=0,6\), os valores são \(P(S=0)=0,135335\), \(P(S=1)=0,162402\) e \(P(S=2)=0,205710\).

## Recursão de Panjer com frequência binomial negativa

Para frequência binomial negativa com parâmetro de forma \(r\) e parâmetro de probabilidade \(p\), os parâmetros \((a,b)\) são \(a=1-p\) e \(b=(r-1)(1-p)\), com \(p_0=p^r\). A recursão de Panjer então se aplica com as mesmas probabilidades de severidade. Com \(r=2\), \(p=0,5\) e probabilidades de severidade \(f_1=0,6\) e \(f_2=0,4\), \(a=0,5\), \(b=0,5\) e \(P(S=0)=0,25\). Então \(P(S=1)=(a+b)f_1P(S=0)=(1,0)(0,6)(0,25)=0,15\), e \(P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0,75)(0,6)(0,15)+(1,0)(0,4)(0,25)=0,0675+0,1=0,1675\).

## Recursão de Panjer com frequência binomial

A frequência binomial com \(n\) tentativas e probabilidade de sucesso \(p\) pertence à classe \((a,b,0)\) com \(a=-p/(1-p)\), \(b=(n+1)p/(1-p)\) e \(p_0=(1-p)^n\). Com \(n=4\), \(p=0,3\) e \(f_1=0,6\), \(a=-0,428571\), \(b=2,142857\) e \(P(S=0)=0,7^4=0,2401\). Então \(P(S=1)=(a+b)f_1P(S=0)=1,714286(0,6)(0,2401)=0,246960\), e \(P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0,642857)(0,6)(0,246960)+(1,714286)(0,4)(0,2401)=0,095256+0,164640=0,259896\).

## Definição e notação

Uma distribuição de frequência nos inteiros não negativos pertence à classe \((a,b,0)\) se existem constantes \(a,b\) tais que \(p_n=(a+b/n)p_{n-1}\) para \(n\ge1\). A recursão de Panjer para a perda agregada \(S=\sum_{i=1}^N X_i\) com severidades inteiras positivas tendo probabilidades \(f_j\) é \(P(S=0)=p_0\) e \(P(S=k)=\sum_{j=1}^k(a+bj/k)f_jP(S=k-j)\) para \(k\ge1\). A frequência Poisson tem \((a,b)=(0,\lambda)\) com \(p_0=e^{-\lambda}\), a binomial negativa com parâmetro de forma \(r\) e probabilidade \(p\) tem \((a,b)=(1-p,(r-1)(1-p))\) com \(p_0=p^r\), e a binomial com parâmetros \((n,p)\) tem \((a,b)=(-p/(1-p),(n+1)p/(1-p))\) com \(p_0=(1-p)^n\).

## Hipóteses e escopo

- A frequência \(N\) pertence à classe \((a,b,0)\) com probabilidades não negativas somando um, e é independente da distribuição de severidade.
- As severidades dos sinistros são inteiros positivos, de modo que a recursão indexa probabilidades discretas \(f_j\); uma massa em zero pode ser tratada separadamente, dividindo as componentes de severidade e de sinistro nulo.
- As probabilidades de severidade \(f_j\) para \(j\ge1\) são conhecidas e somam no máximo um quando a massa de severidade em zero é excluída.
- O parâmetro \(p\) para binomial e binomial negativa deve satisfazer \(0<p<1\), e \(n\) no caso binomial deve ser um inteiro positivo.

## Dedução

Para a soma agregada \(S\) e a contagem \(N\), a função geradora de probabilidades satisfaz \(G_S(z)=G_N(\tilde F(z))\), onde \(\tilde F(z)=\sum_{j\ge1}f_jz^j\). Uma frequência na classe \((a,b,0)\) tem função geradora de probabilidades satisfazendo \((1-az)G_N'(z)=(a+b)G_N(z)\); derivando a composição \(G_S(z)=G_N(\tilde F(z))\) e igualando os coeficientes de \(z^{k-1}\), obtém-se a recursão de Panjer. Concretamente, a recorrência \(p_n=(a+b/n)p_{n-1}\) se traduz na identidade de coeficientes \(kP(S=k)=\sum_{j=1}^k(a k+b j)f_jP(S=k-j)\), e dividindo por \(k\) obtém-se a recursão. Fazendo \(k=0\), obtém-se \(P(S=0)=P(N=0)\), pois todas as severidades positivas não contribuem para uma soma nula.

## Exemplo resolvido

Exemplo Poisson: \(\lambda=2\), \(f_1=0,6\), \(f_2=0,4\). Então \(P(S=0)=e^{-2}=0,135335\), \(P(S=1)=2(0,6)(0,135335)=0,162402\), e \(P(S=2)=(2/2)(0,6)(0,162402)+2(0,4)(0,135335)=0,205710\). Exemplo binomial negativa: \(r=2\), \(p=0,5\), \(f_1=0,6\), então \(a=1-p=0,5\), \(b=(r-1)(1-p)=0,5\) e \(P(S=0)=0,5^2=0,25\). Então \(P(S=1)=(a+b)f_1P(S=0)=(1,0)(0,6)(0,25)=0,15\), e \(P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0,75)(0,6)(0,15)+(1,0)(0,4)(0,25)=0,0675+0,1=0,1675\). Exemplo binomial: \(n=4\), \(p=0,3\), \(a=-0,428571\), \(b=2,142857\), \(P(S=0)=0,2401\) e \(P(S=2)=0,259896\).

## Contraexemplo

A recursão de Panjer exige que a distribuição de frequência esteja na classe \((a,b,0)\). Se \(N\) tem distribuição de dois pontos, por exemplo \(N=0\) com probabilidade 0,5 e \(N=5\) com probabilidade 0,5, então não existem constantes \(a,b\) que satisfaçam \(p_n=(a+b/n)p_{n-1}\) para todo \(n\ge1\), e aplicar a fórmula de Panjer com parâmetros de Poisson ou binomial produz probabilidades erradas. Outra falha é uma distribuição de severidade com massa em zero: se \(P(X=0)>0\), então \(P(S=0)\) não é simplesmente \(P(N=0)\) e \(f_0\) aparece no denominador \((1-af_0)\) da recursão, de modo que a recursão com átomo em zero deve ser modificada. Por fim, usar a recursão para uma frequência que não é \((a,b,0)\), como uma distribuição de série logarítmica com parâmetros não suportados, pode produzir probabilidades negativas.

## Erro comum

Um erro comum é usar \(a+b\) no lugar de \(a+bj/k\) para todo \(j\) na recursão, o que ignora o termo \(j/k\) e fornece probabilidades de ordem superior erradas. Outro erro é misturar parametrizações da binomial negativa: com parâmetro de forma \(r\) e probabilidade \(p\), \(b=(r-1)(1-p)\), e não \((r)(1-p)\) ou \(r(1-p)/p\). No caso binomial, \(a\) é negativo, então os estudantes que omitem o sinal de menos calculam \(P(S=1)\) incorretamente; com \(n=4\), \(p=0,3\), \(f_1=0,6\), o \(P(S=1)\) correto é 0,246960. Por fim, esquecer de normalizar ou esquecer que as probabilidades de severidade para \(j\ge1\) podem somar menos de um quando sinistros nulos são possíveis altera os termos de fronteira.

## Conceitos relacionados

Esta aula se baseia na mistura Poisson-gama e na binomial negativa composta. Ela fornece a base para o resseguro de excesso de sinistralidade agregada e caudas pesadas.
