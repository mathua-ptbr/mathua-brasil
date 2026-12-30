# Distribuições de máxima entropia sob restrições de momentos

O princípio da máxima entropia seleciona a distribuição menos informativa compatível com os momentos conhecidos. Sob restrições de suporte e de momentos, a solução é uma distribuição da família exponencial cujos multiplicadores de Lagrange codificam as restrições.

## Princípio da máxima entropia e restrições de momentos

Dado um conjunto de distribuições $\mathcal P$ que satisfazem a normalização e as restrições de esperança $\mathbb E[f_i(X)]=c_i$, a distribuição de máxima entropia maximiza $H(X)=-\sum p(x)\log_2 p(x)$ sobre $\mathcal P$. Para alfabetos discretos finitos, o ótimo existe se $\mathcal P$ for não vazio. A lagrangiana tem a forma $L(p)=-\sum_x p(x)\log_2 p(x)+\lambda_0(\sum_x p(x)-1)+\sum_i\lambda_i(\sum_x p(x)f_i(x)-c_i)$, e igualar as derivadas a zero fornece a forma da família exponencial
$$p(x)\propto 2^{\sum_i\lambda_i f_i(x)}.$$
Os multiplicadores são escolhidos para satisfazer as restrições, e o máximo é único porque a entropia é estritamente côncava.

## Distribuições discretas: uniforme e geométrica

Com apenas a normalização em um conjunto finito de tamanho $n$, todos os multiplicadores se anulam e a distribuição uniforme maximiza a entropia com $H=\log_2 n$. Para os inteiros não negativos $\{0,1,2,\dots\}$ com média prescrita $\mu$, a distribuição de máxima entropia é a geométrica com parâmetro $1/(1+\mu)$:
$$p(k)=\frac{1}{1+\mu}\left(\frac{\mu}{1+\mu}\right)^k,\qquad H=(1+\mu)\log_2(1+\mu)-\mu\log_2\mu.$$
Para $\mu=1$, isso dá $p(k)=2^{-(k+1)}$ e $H=2$ bits. A distribuição geométrica é o análogo discreto da distribuição exponencial para uma restrição de média.

## Distribuições contínuas: uniforme, exponencial e gaussiana

Em um intervalo limitado $[a,b]$, a densidade de máxima entropia é uniforme com $h=\log_2(b-a)$. Em $[0,\infty)$ com média $\mu$, é exponencial com densidade $e^{-x/\mu}/\mu$ e $h=\log_2(e\mu)$. Em $\mathbb R$ com média $\mu$ e variância $\sigma^2$, é a gaussiana $N(\mu,\sigma^2)$ com $h=\tfrac12\log_2(2\pi e\sigma^2)$. Cada caso decorre da forma da família exponencial com o indicador de suporte e a correspondente restrição de momento ou de suporte; a divergência KL em relação ao maximizador certifica a otimalidade pela desigualdade de Gibbs.

## Teorema

Entre as distribuições que satisfazem a normalização e as restrições de momentos $\mathbb E[f_i(X)]=c_i$, a entropia é maximizada por uma lei da família exponencial
$$p(x)\propto 2^{\sum_i\lambda_i f_i(x)}$$
com multiplicadores escolhidos para atender às restrições. Igualar a derivada da lagrangiana a zero fornece $\log_2 p(x)=\text{const}+\sum_i\lambda_i f_i(x)$ no suporte, e a concavidade estrita da entropia torna o maximizador único. As leis uniforme, geométrica, exponencial e gaussiana são as instâncias para suas respectivas restrições de suporte e de momentos.

## Exemplo resolvido

Tome uma distribuição geométrica com média $\mu=3$. Sua entropia máxima é
$$H=(1+3)\log_2 4-3\log_2 3=4\cdot 2-3\cdot 1.584963=8-4.754889=3.245112\text{ bits}.$$
As probabilidades geométricas são $p(k)=\tfrac14(\tfrac34)^k$ para $k=0,1,2,\dots$ com média $\mu=(1-p)/p=3$. Para comparação, uma distribuição uniforme em cinco pontos tem entropia $\log_2 5=2.321928$ bits, mas não corresponde a uma restrição de cauda geométrica, enquanto uma densidade exponencial com média 4 tem entropia diferencial $\log_2(4e)=2+1.442695=3.442695$ bits. Uma gaussiana com variância 4 tem $h=\tfrac12\log_2(8\pi e)=3.047096$ bits.

## Contraexemplo

Não existe distribuição uniforme de máxima entropia sobre os inteiros não negativos infinitos enumeráveis. Se atribuirmos probabilidade igual a cada inteiro não negativo, a massa total não pode somar um. A distribuição geométrica maximiza a entropia sob uma restrição de média finita, e sem qualquer restrição de média o supremo da entropia sobre distribuições no conjunto enumerável é infinito, pois é possível espalhar massa sobre um prefixo finito arbitrariamente grande. Afirmar que a uniforme de suporte finito se estende diretamente ao suporte enumerável infinito é falso.

### Erro comum

Um erro comum é aplicar a forma gaussiana de máxima entropia a uma variável com suporte em $[0,\infty)$, onde a gaussiana atribui valores negativos e não é viável. Outro erro é maximizar a entropia sem impor as restrições de esperança e então citar a distribuição uniforme; as restrições de momentos são precisamente o que produz as formas geométrica, exponencial ou gaussiana.

## Conceitos relacionados

Esta aula se apoia na divergência KL e na desigualdade de Gibbs e conduz à modelagem por máxima entropia, às famílias exponenciais e ao teorema de Sanov.
