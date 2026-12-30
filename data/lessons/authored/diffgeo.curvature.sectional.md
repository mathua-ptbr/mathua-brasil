# Curvatura seccional

A curvatura seccional associa um número real a cada 2-plano tangente. Ela empacota o tensor de curvatura de uma forma geometricamente significativa e determina o tensor por polarização.

## Definição

Seja $(M,g)$ uma variedade riemanniana e $P\subseteq T_pM$ um subespaço bidimensional. Para $u,v\in P$ linearmente independentes, a curvatura seccional de $P$ é
$$K(P)=\frac{\langle R(u,v)v,u\rangle}{\langle u,u\rangle\langle v,v\rangle-\langle u,v\rangle^2}.$$
O denominador é a área ao quadrado do paralelogramo gerado por $u$ e $v$ e é positivo porque $u$ e $v$ são linearmente independentes. O número é independente da base escolhida para $P$. Para uma superfície, $K(P)$ é a curvatura gaussiana no ponto.

## Teorema e demonstração

**Teorema.** A curvatura seccional determina o tensor de curvatura por polarização. Uma variedade riemanniana tem curvatura seccional constante $K$ se e somente se
$$R(X,Y)Z=K\bigl(\langle Y,Z\rangle X-\langle X,Z\rangle Y\bigr)$$
para todos os campos vetoriais. Em dimensão dois, a curvatura escalar é $S=2K$, e para uma superfície em $\mathbb R^3$ com curvaturas principais $k_1,k_2$ em um ponto, a curvatura gaussiana é $K=k_1k_2$.

**Esboço da demonstração.** Escolha um par ortonormal $e_i,e_j$ que gera cada 2-plano coordenado e seja $R_{ijij}=K_{ij}$. A simetria de par e a identidade de Bianchi algébrica expressam cada componente $R_{ijkl}$ como combinação linear dos valores $R_{ijij}$. Essa reconstrução é a polarização no espaço dos tensores de curvatura algébricos. Se todas as curvaturas seccionais são iguais a $K$, então cada componente tem a forma de curvatura constante. Reciprocamente, o tensor de curvatura constante exibido fornece $K$ em todo par ortonormal e termos cruzados nulos. Em dimensão dois há apenas um 2-plano, então a única componente é igual a $K$ e o traço de Ricci é $K$ em ambas as direções, resultando na curvatura escalar $2K$. Para uma superfície em $\mathbb R^3$, a equação de Gauss diz que $K=\det S=k_1k_2$.

## Exemplo resolvido

Em uma esfera redonda de raio $R=2$, todo 2-plano tangente tem curvatura seccional $K=1/R^2=1/4$. Se $u$ e $v$ são vetores tangentes ortogonais de comprimentos 3 e 4, o denominador é $9\cdot16=144$. Como $K=1/4$, o numerador deve ser $K\cdot144=36$, e de fato $\langle R(u,v)v,u\rangle=36$. Em um cilindro plano, a curvatura gaussiana é $K=0$, embora uma das curvaturas principais seja não nula.

## Contraexemplo

Escalar uma métrica por um fator positivo $c^2$ escala a curvatura seccional por $c^{-2}$. A esfera unitária tem $K=1$, enquanto a esfera de raio 2 tem $K=1/4$; a curvatura seccional não é invariante sob escalonamento da métrica. Além disso, uma forma bilinear simétrica sobre 2-planos com os sinais de Bianchi errados pode não vir de um tensor de curvatura, de modo que nem toda atribuição de números a planos é realizada.

## Erros comuns

A curvatura seccional não é a curvatura de Ricci de um vetor nem a curvatura escalar de um ponto. Em dimensão $n$, a curvatura de Ricci sobre um vetor unitário é a soma das $n-1$ curvaturas seccionais dos planos que o contêm, e a curvatura escalar é a soma, sobre uma base ortonormal, dos termos de Ricci. Convenções de sinal para $R$ também alteram o sinal de $K$.

## Conceitos relacionados

Baseia-se no tensor de curvatura e nos postos de formas bilineares. Conduz à curvatura de Ricci, à curvatura escalar, a Gauss-Bonnet e aos teoremas de comparação.
