# Ruído gaussiano colorido e preenchimento espectral de água

Quando o ruído gaussiano não é branco, sua densidade espectral de potência varia com a frequência. Dividir a banda em subcanais estreitos transforma o ruído colorido em um canal gaussiano paralelo cuja alocação ótima de potência é o preenchimento espectral de água.

## Ruído colorido como subcanais paralelos

Um canal gaussiano de tempo discreto com ruído colorido tem uma matriz de covariância de ruído cujos autovalores representam variâncias em modos ortogonais de frequência ou de Karhunen-Loève. De forma equivalente, um canal de tempo contínuo com densidade espectral de potência de ruído $S_N(f)$ pode ser aproximado dividindo a banda em pequenos intervalos de largura $\Delta f$, cada um se comportando como um subcanal gaussiano independente com variância de ruído $N_i\approx S_N(f_i)\Delta f$. A densidade de potência transmitida $S_X(f)$ integra-se à potência total $P$ ao longo da banda e a capacidade em bits por segundo é
$$C=\int_{W}\log_2\left(1+\frac{S_X(f)}{S_N(f)}\right)df$$
para um canal de banda base real com fator apropriado que leva em conta espectros unilateral e bilateral.

## Preenchimento espectral de água

Maximizar a integral sujeita a $\int S_X(f)df\le P$ e $S_X(f)\ge0$ fornece a densidade espectral de potência do preenchimento de água
$$S_X(f)=(\nu-S_N(f))^+$$
com $\nu$ escolhido de modo que a parte positiva se integre a $P$. As frequências em que $S_N(f)\ge\nu$ não recebem potência. Na aproximação amostrada com variâncias de ruído $N_1,\dots,N_m$, a alocação é $P_i=(\nu-N_i)^+$ exatamente como no preenchimento de água gaussiano paralelo. Quando $S_N(f)$ é constante (ruído branco), todas as frequências ativas recebem a mesma densidade de potência e a alocação do preenchimento de água é plana.

## Exemplos com ruído branco versus colorido

Para três subcanais com variâncias de ruído $N=(1,2,3)$ e potência total $P=6$, todos os três estão ativos porque o nível de água $\nu=(P+\sum N_i)/3=4$ excede a maior variância de ruído, 3. As alocações são $P=(3,2,1)$ e a capacidade é 1,707519 bits por uso. Se $P$ for pequeno, alguns subcanais ficam inativos; por exemplo, com $N=(1,3)$ e $P=1$, a variância de ruído 3 está acima do nível de água e toda a potência vai para o canal mais silencioso. Tratar o ruído como branco com variância média subestima o benefício de favorecer as bandas silenciosas.

## Dedução

Divida a banda em intervalos estreitos de largura $df$ nos quais o ruído é aproximadamente plano com variância $N_i\approx S_N(f_i)\,df$. Aplicando a fórmula da capacidade gaussiana paralela e fazendo $df\to0$, obtém-se $C=\int_W\log_2(1+S_X(f)/S_N(f))\,df$. Maximizar sujeito a $S_X(f)\ge0$ e $\int_W S_X(f)\,df\le P$ tem a condição lagrangiana $1/(S_N(f)+S_X(f))=1/\nu$ nas frequências ativas, de modo que $S_X(f)=(\nu-S_N(f))^+$ com $\nu$ escolhido para que a parte positiva se integre a $P$. As frequências com $S_N(f)\ge\nu$ recebem potência zero.

## Exemplo resolvido

Considere três subcanais paralelos de ruído colorido com variâncias $N_1=1$, $N_2=2$, $N_3=3$ e potência total $P=6$. O nível de água é
$$\nu=\frac{P+N_1+N_2+N_3}{3}=\frac{6+1+2+3}{3}=\frac{12}{3}=4.$$
Como $4>3$, todos os três canais estão ativos com potências $P_1=3$, $P_2=2$, $P_3=1$. A capacidade é
$$C=\tfrac12\log_2\left(1+\frac31\right)+\tfrac12\log_2\left(1+\frac22\right)+\tfrac12\log_2\left(1+\frac13\right)=\tfrac12\log_2 4+\tfrac12\log_2 2+\tfrac12\log_2\frac43.$$
Numericamente, isso é $1+0,5+0,207519=1,707519$ bits por uso. Para comparação, potências iguais $P_i=2$ dão $\tfrac12(\log_2 3+\log_2 2+\log_2 5/3)=1,660964$ bits, inferior em 0,046555 bits por uso.

## Contraexemplo

Usar a variância média do ruído como se o ruído fosse branco não é ótimo. Para $N=(1,2,3)$ e $P=6$, a variância média do ruído é 2, e alocar $P_i=2$ por subcanal com base nessa média dá capacidade de 1,660964 bits por uso. A capacidade verdadeira do preenchimento de água é 1,707519 bits por uso. Por outro lado, fingir que todas as bandas são tão silenciosas quanto a melhor banda superestimaria a capacidade e atribuiria potência simultânea impossível a todas as frequências.

### Erro comum

Um erro comum é alocar potência uniformemente ao longo da frequência independentemente da densidade espectral de ruído, ou tratar a capacidade com ruído colorido como igual à fórmula de Shannon-Hartley para ruído branco com potência média de ruído. Outro erro é ignorar a condição de banda inativa $(\nu-N_i)^+$, o que pode produzir alocações de potência negativas quando alguns subcanais são muito ruidosos.

## Conceitos relacionados

Esta aula baseia-se em canais gaussianos paralelos e leva à capacidade MIMO por meio da decomposição em automodos e ao carregamento prático de potência em multicarreadoras.
