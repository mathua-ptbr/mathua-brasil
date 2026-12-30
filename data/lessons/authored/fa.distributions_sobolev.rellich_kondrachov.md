# Teorema de Rellich-Kondrachov

O teorema de Rellich-Kondrachov eleva a imersão contínua de Sobolev a uma imersão compacta para expoentes de Lebesgue subcríticos em domínios limitados. A compacidade falha no expoente crítico e exige a limitação do domínio ou decaimento no infinito.

## Imersão compacta para expoentes subcríticos

Seja $\Omega\subseteq\mathbb{R}^n$ um domínio de Lipschitz limitado e seja $1\le p<n$.

## Teorema

Então $W^{1,p}(\Omega)$ imerge compactamente em $L^q(\Omega)$ para todo $q<p^*=np/(n-p)$. Isto é, o operador de imersão é contínuo e leva conjuntos limitados em $W^{1,p}$ a conjuntos relativamente compactos em $L^q$. O teorema também fornece imersão compacta em $C^{0,\alpha}(\overline\Omega)$ para $\alpha<1-n/p$ quando $p>n$, e, mais geralmente, $W^{k,p}$ em $L^q$ para $q<np/(n-kp)$ quando $kp<n$.

### Esboço da demonstração

**Esboço da demonstração:** estenda as funções a um domínio de Lipschitz ligeiramente maior, aproxime por suavizações (mollifications) e mostre que as funções suavizadas são uniformemente limitadas e equicontínuas em $C(\overline\Omega)$ pela imersão de Sobolev e por estimativas de translação. O teorema de Arzelà-Ascoli fornece uma subsequência uniformemente convergente; a interpolação entre $L^1$ e $L^{p^*}$ controla a diferença entre as funções suavizadas e as originais.

## Exemplo resolvido

Com $n=8$ e $p=3$ temos $p^*=24/5=4,8$, de modo que o maior inteiro $q$ estritamente abaixo de $p^*$ é 4.

## Expoente crítico e perda de compacidade

No expoente crítico $q=p^*$ a imersão $W^{1,p}(\Omega)\to L^{p^*}(\Omega)$ é contínua, mas não compacta. Uma sequência concentrante de funções tipo bump (colinas suaves) com suporte em bolas de raio $\varepsilon_k\to0$ centradas em pontos distintos de $\Omega$ pode ser normalizada de modo a ter norma $W^{1,p}$ limitada, enquanto a massa em $L^{p^*}$ se concentra perto dos centros, sem subsequência fortemente convergente em $L^{p^*}$. Esta é a razão analítica pela qual não linearidades críticas em equações elípticas exigem argumentos de concentração-compacidade. Para $n=8$ e $p=3$ o expoente crítico é $p^*=24/5=4,80$. A falha de compacidade no ponto extremo não é um defeito da demonstração, mas um fenômeno genuíno: translações de um bump fixo para posições diferentes, ou dilatações dele, produzem sequências fracamente nulas sem limite forte em $L^{p^*}$.

## Contagem de expoentes admissíveis e não imersão acima do crítico

Para um limite superior inteiro $Q$, o número de expoentes inteiros $q$ com $1\le q\le Q$ e $q<p^*$ é $\min(Q,\lceil p^*\rceil-1)$, pois o maior inteiro admissível é $\lceil p^*\rceil-1$. Com $n=3$ e $p=2$ obtemos $p^*=6$ e maior inteiro admissível 5; se $Q=10$ há 5 expoentes admissíveis 1, 2, 3, 4, 5, e se $Q=4$ há 4. Para $q>p^*$ a imersão pode falhar até mesmo no sentido contínuo em um domínio limitado: em uma bola, a função singular $u(x)=|x|^{-\alpha}$ pertence a $W^{1,p}$ quando $\alpha<n/p-1$ e pertence a $L^q$ quando $\alpha<n/q$; escolher $\alpha$ entre $n/q$ e $n/p-1$ é possível exatamente quando $q>p^*$. Em domínios ilimitados, mesmo a imersão subcrítica pode não ser compacta, pois translações de um bump fixo de suporte compacto escapam para o infinito sem subsequência fortemente convergente.

## Contraexemplo

Seja $\Omega$ a bola unitária em $\mathbb{R}^n$ com $1\le p<n$ e seja $\varphi$ um bump suave não nulo com suporte na bola unitária. Para $\varepsilon_k>0$ escolha bolas disjuntas $B_k\subset\Omega$ de raio $\varepsilon_k$ e defina $u_k(x)=\varepsilon_k^{-(n-p)/p}\varphi((x-x_k)/\varepsilon_k)$ em $B_k$ e zero fora. Uma mudança de variáveis mostra que $\|u_k\|_{W^{1,p}}$ é limitada independentemente de $k$ e que $\|u_k\|_{L^{p^*}}$ é uma constante positiva independente de $k$. Os suportes de $u_k$ e $u_j$ são disjuntos para $k\ne j$, logo $\|u_k-u_j\|_{L^{p^*}}$ é limitado inferiormente por uma constante positiva. Portanto, $(u_k)$ não tem subsequência convergente em $L^{p^*}$, o que prova que a imersão em $q=p^*$ não é compacta.

### Erro comum

Incluir o expoente crítico $q=p^*$ como compacto, ou esquecer a hipótese de limitação do domínio. Em $\mathbb{R}^n$, transladar um bump fixo para o infinito fornece uma sequência limitada em $W^{1,p}$ sem subsequência convergente em qualquer $L^q$; o teorema precisa de um domínio limitado ou de uma hipótese de extensão/decaimento para a compacidade.

## Conceitos relacionados

Esta aula se apoia no teorema de imersão de Sobolev e na compacidade em espaços métricos. Ela prepara para equações diferenciais parciais elípticas, teoria espectral de laplacianos e provas variacionais de existência.
