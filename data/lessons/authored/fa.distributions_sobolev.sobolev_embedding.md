# Teorema de imersão de Sobolev

Os teoremas de imersão de Sobolev comparam a regularidade de Sobolev com a integrabilidade e a continuidade. Para $p<n$, um espaço de Sobolev se imerge em um espaço de Lebesgue com expoente conjugado de Sobolev, enquanto para $p>n$ ele se imerge em funções Hölder-contínuas.

## Imersão de Lebesgue-Sobolev e o expoente conjugado

Seja $1\le p<n$ e seja $k$ um inteiro positivo com $kp<n$.

## Teorema

O teorema de imersão de Sobolev afirma que $W^{k,p}(\mathbb{R}^n)$ se imerge continuamente em $L^{p^*}(\mathbb{R}^n)$, onde $1/p^*=1/p-k/n$, isto é, $p^*=np/(n-kp)$. Existe uma constante $C=C(n,k,p)$ tal que $\|u\|_{p^*}\le C\|u\|_{W^{k,p}}$ para todo $u\in W^{k,p}$. O mesmo enunciado vale em um domínio limitado com a propriedade de extensão, como um domínio lipschitziano limitado.

### Esboço da demonstração

**Esboço da demonstração:** para $k=1$, a desigualdade de Gagliardo-Nirenberg-Sobolev limita $\|u\|_{p^*}$ por $\|\nabla u\|_p$ para $u$ suave de suporte compacto; a estimativa segue ao representar $u$ como integral de suas derivadas ao longo das direções coordenadas e aplicar Hölder e Minkowski repetidamente. Iterar a estimativa para $k=1$ fornece a versão de ordem $k$.

## Exemplo resolvido

Para $n=9$, $k=1$ e $p=3$, o expoente é $p^*=9\cdot3/(9-1\cdot3)=27/6=4,50$.

## Imersão de Morrey para p supercrítico

Quando $p>n$ e $k=1$, o espaço de Sobolev $W^{1,p}(\mathbb{R}^n)$ se imerge no espaço das funções Hölder-contínuas $C^{0,\alpha}$ com expoente $\alpha=1-n/p$, no sentido de que toda $u\in W^{1,p}$ possui um representante contínuo satisfazendo $|u(x)-u(y)|\le C|x-y|^{\alpha}\|\nabla u\|_p$ para todos $x,y$. Mais geralmente, $W^{k,p}$ se imerge em $C^{m,\alpha}$ quando $m<k-n/p$ e $\alpha\le k-n/p-m$, com a convenção de extremidade. **Esboço da demonstração:** a desigualdade de Morrey limita a oscilação de $u$ em bolas por $\|\nabla u\|_p$ vezes uma potência do raio; tomar a média sobre bolas centradas em $x$ e $y$ fornece a estimativa de Hölder. Com $n=9$ e $p=13$, obtemos $\alpha=1-9/13=4/13=0,3076\ldots$, que arredonda para 0,31. A condição $p>n$ é ótima: para $p\le n$, uma função de Sobolev não precisa ser contínua nem limitada.

## Expoente crítico e integrabilidade de fronteira

O valor $p^*=np/(n-p)$ (ou $np/(n-kp)$ para ordem $k$) é chamado de conjugado de Sobolev. É o expoente forçado pela invariância de escala: a reescala $u_\varepsilon(x)=\varepsilon^{-(n-p)/p}\varphi(x/\varepsilon)$ mantém invariantes a norma $L^{p^*}$ e a norma $L^p$ do gradiente. Para $q<p^*$, domínios limitados se imergem por Hölder a partir de $L^{p^*}$; para $q>p^*$, singularidades como $|x|^{-\alpha}$ em uma bola pertencem a $W^{1,p}$ mas não a $L^q$ quando $q>p^*$. O limiar crítico para a fórmula de ordem $k$ é $p=n/k$, onde $kp=n$ e a fórmula do conjugado tem denominador zero; esse caso extremo exige refinamentos de Orlicz ou BMO em vez de um único expoente de Lebesgue. Para $n=15$ e $k=3$, o limiar crítico é $p=n/k=15/3=5$.

## Contraexemplo

Seja $B$ a bola unitária em $\mathbb{R}^3$ e considere $u(x)=|x|^{-1/4}$ em $B$. Como $|\nabla u(x)|=(1/4)|x|^{-5/4}$, perto de 0 temos $|u|^2=|x|^{-1/2}$ e $|\nabla u|^2=(1/16)|x|^{-5/2}$. Em coordenadas polares, o elemento de volume é $r^2\,dr\,d\sigma$, então $\int_0^1 r^{2-1/2}\,dr$ converge, enquanto $\int_0^1 r^{2-5/2}\,dr=\int_0^1r^{-1/2}\,dr$ também converge. Logo, $u\in H^1(B)=W^{1,2}(B)$, mas $u$ é ilimitada perto de 0 e não possui representante contínuo. Isso mostra que a regularidade de Sobolev não implica continuidade quando $p\le n$.

### Erro comum

Aplicar a imersão de continuidade de Morrey quando $p\le n$, ou afirmar que funções de $W^{1,p}$ são sempre contínuas ou limitadas. A continuidade exige a condição supercrítica $p>n$ (com a condição correspondente $k-n/p>0$ para ordem superior) e, mesmo assim, obtém-se um representante Hölder-contínuo, e não diferenciabilidade clássica além da ordem de Sobolev.

## Conceitos relacionados

Esta aula se apoia em espaços de Sobolev em domínios e desigualdades de Hölder. Ela prepara o teorema de Rellich-Kondrachov, a regularidade elíptica e o cálculo variacional.
