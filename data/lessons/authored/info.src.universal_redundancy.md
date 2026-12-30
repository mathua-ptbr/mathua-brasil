# Codificação universal de fontes e redundância minimax

Um código universal comprime dados de uma família de fontes sem saber qual membro produziu os dados. Seu desempenho é avaliado pela redundância em relação ao melhor código para a fonte verdadeira e pela redundância minimax sobre toda a família.

## Códigos universais e redundância minimax

Seja $\mathcal P$ uma classe de leis de probabilidade sobre cadeias finitas de comprimento $n$ e suponha que um código atribua probabilidade $q(x^n)$ a cada cadeia. Para uma lei verdadeira $p_\theta$, a redundância é
$$R_n(\theta)=D(p_\theta\Vert q)=\mathbb E_{p_\theta}\left[\log_2\frac{p_\theta(X^n)}{q(X^n)}\right],$$
que é o excesso esperado de comprimento de código. A redundância minimax é $\inf_q\sup_{\theta} R_n(\theta)$. Um código universal para uma família infinita atinge redundância que cresce sublinearmente em $n$ em relação ao comprimento de descrição da família e, para famílias finitas de parâmetros, tipicamente cresce como $(d/2)\log_2 n$.

## Mistura de Krichevsky-Trofimov para fontes binárias

O estimador de Krichevsky-Trofimov usa a mistura Beta$(1/2,1/2)$ sobre o parâmetro de Bernoulli desconhecido $\theta$. Para uma cadeia binária de comprimento $n$ com $k$ uns, sua probabilidade atribuída é
$$P_{KT}(x^n)=\frac{\prod_{i=0}^{k-1}(i+1/2)\prod_{j=0}^{n-k-1}(j+1/2)}{n!}.$$
A probabilidade preditiva sequencial de um um após $k$ uns e $n-k$ zeros é $(k+1/2)/(n+1)$. A redundância induzida sobre as leis de Bernoulli satisfaz $R_n\le \tfrac12\log_2 n+1$ bits para todos os parâmetros, o que permanece finito por símbolo quando $n\to\infty$.

## Codificação enumerativa e classes de tipo

Para uma cadeia binária de comprimento $n$ com exatamente $k$ uns, a classe de tipo tem $\binom{n}{k}$ cadeias. Um código enumerativo pode indexar a cadeia dentro de sua classe de tipo usando $\lceil\log_2\binom{n}{k}\rceil$ bits. O próprio parâmetro de tipo $k$ precisa de cerca de $\tfrac12\log_2 n$ bits, de modo que um código universal enumerativo em dois estágios paga uma sobrecarga logarítmica por bloco que se anula por símbolo. O expoente é a entropia binária $h_2(k/n)$ vezes $n$, a menos de termos logarítmicos.

## Dedução

Para uma cadeia binária com $k$ uns, a mistura de Krichevsky-Trofimov atribui probabilidade
$$P_{KT}(x^n)=\frac{\prod_{i=0}^{k-1}(i+1/2)\prod_{j=0}^{n-k-1}(j+1/2)}{n!},$$
que é a integral Beta$(1/2,1/2)$ de $\theta^k(1-\theta)^{n-k}$. Comparando isso com a probabilidade de Bernoulli de máxima verossimilhança $(k/n)^k(1-k/n)^{n-k}$ e aplicando as cotas de Stirling, obtém-se a cota de redundância $R_n\le\tfrac12\log_2 n+1$ bits. Dentro de uma classe de tipo de $\binom{n}{k}$ cadeias, a codificação enumerativa usa $\lceil\log_2\binom{n}{k}\rceil$ bits e descrever $k$ acrescenta cerca de $\tfrac12\log_2 n$ bits.

## Exemplo resolvido

Tome um bloco binário de comprimento $n=4$ com $k=1$ um. A classe de tipo tem $\binom41=4$ cadeias, então um índice enumerativo usa $\log_2 4=2$ bits. A probabilidade KT de qualquer cadeia específica desse tipo é
$$P_{KT}=\frac{(1/2)(1/2)(3/2)(5/2)}{4!}=\frac{15/16}{24}=\frac{5}{128}.$$
Seu comprimento de código ideal é $-\log_2(5/128)=\log_2(128/5)=4.678072$ bits. A cota superior KT correspondente para comprimento de bloco $n=4$ é $\tfrac12\log_2 4+1=2$ bits para a redundância, e a diferença entre o comprimento e a entropia do tipo é consistente com essa cota.

## Contraexemplo

Nenhum código pode ter redundância zero para toda distribuição em uma classe não trivial. Com um único código binário sobre cadeias de comprimento $n$, a massa de probabilidade deve somar um sobre $2^n$ cadeias. Um código otimizado para uma moeda honesta atribui comprimento esperado total próximo de $n$ bits; em uma fonte altamente enviesada cuja entropia é próxima de zero, o mesmo código paga perto de $n$ bits e tem redundância tendendo a $n$. A redundância minimax é necessariamente positiva e cresce pelo menos logaritmicamente com $n$ para um contínuo de parâmetros.

### Erro comum

Um erro comum é confundir a probabilidade KT com a probabilidade verdadeira de máxima verossimilhança $\hat\theta^k(1-\hat\theta)^{n-k}$ ou esquecer que a codificação universal paga o custo de descrever o tipo. Outro erro é esperar que Lempel-Ziv ou a codificação aritmética com um modelo fixo ingênuo atinjam redundância zero em toda fonte.

## Conceitos relacionados

Esta aula se baseia na divergência KL, na desigualdade de Gibbs e na codificação de Lempel-Ziv e prepara o caminho para o método dos tipos e o teorema de Sanov.
