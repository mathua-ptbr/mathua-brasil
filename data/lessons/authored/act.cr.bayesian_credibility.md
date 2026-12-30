# Credibilidade bayesiana exata e prioris conjugadas

A credibilidade bayesiana atualiza uma distribuição a priori sobre um parâmetro de risco com os dados observados para produzir uma distribuição a posteriori. Para famílias conjugadas como Poisson-gama e binomial-beta, a distribuição a posteriori tem a mesma forma da priori com parâmetros atualizados, e a média a posteriori é uma média ponderada pela credibilidade entre a média a priori e a média observada. A credibilidade bayesiana exata fornece o referencial teórico com o qual os métodos de credibilidade linear são comparados.

## Média a posteriori Poisson-gama

Suponha que a frequência de sinistros $\Lambda$ tenha uma distribuição a priori Gama com parâmetro de forma $\alpha$ e taxa $\beta$, de modo que a média a priori é $\alpha/\beta$. Condicionalmente a $\Lambda=\lambda$, o número de sinistros $X$ ao longo de uma exposição de $E$ anos é Poisson com média $\lambda E$ (ou, se $E=1$ e vários anos forem observados, média $\lambda E$ com verossimilhança de Poisson proporcional a $\lambda^Xe^{-\lambda E}$). Multiplicando a densidade a priori gama pela verossimilhança de Poisson, obtém-se uma distribuição a posteriori que é Gama com forma $\alpha+X$ e taxa $\beta+E$. A média a posteriori é $\mathrm{E}[\Lambda\mid X,E]=(\alpha+X)/(\beta+E)$. Com $\alpha=2$, $\beta=5$, $X=10$ e $E=3$, a média a posteriori é $(2+10)/(5+3)=12/8=1,5$ sinistros por ano.

## Desvio padrão a posteriori da frequência de sinistros

A variância a posteriori de uma distribuição Gama($\alpha'$, taxa $\beta'$) é $\alpha'/(\beta')^2$, então, com $\alpha'=\alpha+X$ e $\beta'=\beta+E$, o desvio padrão a posteriori é $\sqrt{\alpha+X}/(\beta+E)$. Com $\alpha=2$, $\beta=5$, $X=10$ e $E=3$, isso é $\sqrt{12}/8=3,464102/8=0,433013$. A média a posteriori também pode ser escrita como $Z(X/E)+(1-Z)(\alpha/\beta)$ com peso de credibilidade $Z=E/(\beta+E)$; aqui o peso é $3/8=0,375$, a frequência observada é $10/3=3,3333$, a média a priori é 0,4, e $0,375(3,3333)+0,625(0,4)=1,5$.

## Média a posteriori binomial-beta

Para uma verossimilhança binomial, suponha que uma probabilidade de sinistro $\theta$ tenha uma priori Beta($a,b$) com média $a/(a+b)$. Observar $X$ sinistros em $n$ ensaios independentes fornece a posteriori Beta($a+X,b+n-X$), com média a posteriori $\mathrm{E}[\theta\mid X,n]=(a+X)/(a+b+n)$. Com $a=2$, $b=3$, $n=10$ e $X=4$, a média a posteriori é $(2+4)/(2+3+10)=6/15=0,4$. Isso é novamente uma média ponderada pela credibilidade: peso $Z=n/(a+b+n)=10/15=0,6667$ sobre a proporção observada $X/n=0,4$ e $1-Z=0,3333$ sobre a média a priori $2/5=0,4$, que por acaso coincidem aqui.

## Definição e notação

Na credibilidade bayesiana exata, uma densidade a priori $\pi(\theta)$ é combinada com uma verossimilhança $L(\theta\mid\text{dados})$ para formar a densidade a posteriori $\pi(\theta\mid\text{dados})\propto\pi(\theta)L(\theta\mid\text{dados})$. Para uma priori Gama($\alpha$, taxa $\beta$) sobre uma taxa de Poisson e $X$ sinistros observados ao longo de uma exposição $E$, a posteriori é Gama($\alpha+X,\beta+E$) com média $(\alpha+X)/(\beta+E)$ e desvio padrão $\sqrt{\alpha+X}/(\beta+E)$. Para uma priori Beta($a,b$) sobre uma probabilidade binomial e $X$ sinistros em $n$ ensaios, a posteriori é Beta($a+X,b+n-X$) com média $(a+X)/(a+b+n)$. Todos os parâmetros devem ser positivos e a exposição ou o número de ensaios deve ser positivo para a atualização.

## Hipóteses e escopo

- Os dados são gerados condicionalmente a partir de uma verossimilhança de Poisson com exposição de taxa $E$ ou de uma verossimilhança binomial com $n$ ensaios independentes, e as observações são independentes condicionalmente ao parâmetro.
- A priori pertence a uma família conjugada (Gama para taxa de Poisson, Beta para probabilidade binomial), de modo que a posteriori permanece nessa família com parâmetros atualizados.
- A priori Gama é parametrizada por forma e taxa; usar um parâmetro de escala altera a atualização para escala recíproca e deve ser tratado de forma consistente.
- Os resumos a posteriori pressupõem que a verossimilhança completa é resumida pelas estatísticas suficientes $X$ e $E$ (ou $X$ e $n$) e que nenhuma outra informação de covariável é condicionada.

## Dedução

Para Poisson-gama, a densidade a priori é proporcional a $\lambda^{\alpha-1}e^{-\beta\lambda}$ e a verossimilhança para $X$ sinistros ao longo de uma exposição $E$ é proporcional a $\lambda^Xe^{-\lambda E}$. Multiplicando, obtém-se $\lambda^{(\alpha+X)-1}e^{-(\beta+E)\lambda}$, o núcleo de uma densidade Gama($\alpha+X,\beta+E$), então a constante de normalização é $(\beta+E)^{\alpha+X}/\Gamma(\alpha+X)$. A média de Gama($\alpha',\beta'$) é $\alpha'/\beta'$ e a variância é $\alpha'/(\beta')^2$, o que fornece a média e o desvio padrão indicados. Para binomial-beta, a priori $\theta^{a-1}(1-\theta)^{b-1}$ multiplicada pela verossimilhança $\theta^X(1-\theta)^{n-X}$ fornece $\theta^{a+X-1}(1-\theta)^{b+n-X-1}$, um núcleo Beta($a+X,b+n-X$) com média $(a+X)/(a+b+n)$.

## Exemplo resolvido

Seja a frequência de sinistros a priori Gama com forma $\alpha=2$ e taxa $\beta=5$, de modo que a média a priori é $2/5=0,4$. Ao longo de uma exposição $E=3$ anos, observam-se $X=10$ sinistros. A posteriori Poisson-gama é Gama com forma $2+10=12$ e taxa $5+3=8$, fornecendo média a posteriori $12/8=1,5$ sinistros por ano e desvio padrão a posteriori $\sqrt{12}/8=0,433013$. Como verificação pela média ponderada, o peso de credibilidade é $E/(\beta+E)=3/8=0,375$, a frequência observada é $10/3=3,3333$, e $0,375(3,3333)+0,625(0,4)=1,5$. Para binomial-beta com priori Beta(2,3), $n=10$ ensaios e $X=4$ sinistros, a média a posteriori é $(2+4)/(2+3+10)=6/15=0,4$.

## Contraexemplo

Se os dados forem sobredispersos em relação à verossimilhança de Poisson ou binomial assumida, a atualização conjugada subestima a incerteza a posteriori. Por exemplo, se os sinistros chegam em agrupamentos de modo que a variância condicional exceda a média de Poisson, o modelo Gama-Poisson se ajusta mal e o desvio padrão a posteriori $\sqrt{\alpha+X}/(\beta+E)$ é pequeno demais. Outra falha é misturar as parametrizações de taxa e de escala: uma priori Gama declarada com escala $\theta$ tem média $\alpha\theta$ e variância $\alpha\theta^2$, e a atualização com exposição $E$ altera o denominador da escala de maneira diferente; substituir a parametrização errada fornece uma média a posteriori incorreta. Por fim, se a exposição $E$ não corresponder às unidades de tempo da priori da taxa, a atualização mistura escalas incompatíveis.

## Erro comum

Um erro comum é atualizar apenas o parâmetro de forma e deixar a taxa a priori inalterada, obtendo $(\alpha+X)/\beta$ em vez de $(\alpha+X)/(\beta+E)$. A exposição deve aumentar o denominador porque mais exposição fornece informação sobre a taxa. Outro erro é fazer a média entre as médias a priori e observada com pesos iguais ou com peso $E/(\alpha+\beta+E)$ em vez de $E/(\beta+E)$ para o modelo Poisson-gama. No modelo binomial-beta, os estudantes frequentemente esquecem de incluir tanto $a+b$ quanto $n$ no denominador ou escrevem $(a+X)/(a+b+X)$ em vez de $(a+X)/(a+b+n)$.

## Conceitos relacionados

Esta aula se baseia em Credibilidade clássica de flutuação limitada e no teorema de Bayes com prioris. Ela fornece a base para a credibilidade linear empírica de Buhlmann.
