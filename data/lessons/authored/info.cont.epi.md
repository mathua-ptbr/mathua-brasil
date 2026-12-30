# Desigualdade da potência de entropia

A desigualdade da potência de entropia compara a entropia diferencial de uma soma de variáveis aleatórias contínuas independentes com as entropias das parcelas. É o análogo na teoria da informação do fato de que as variâncias se somam para variáveis independentes.

## Potência de entropia e extremalidade gaussiana

A potência de entropia de uma variável aleatória contínua $X$ com entropia diferencial finita $h(X)$ em bits é
$$N(X)=\frac{1}{2\pi e}2^{2h(X)}.$$
Para uma variável gaussiana com variância $\sigma^2$, a entropia diferencial é $h=\tfrac12\log_2(2\pi e\sigma^2)$, logo $N(X)=\sigma^2$. Em geral $N(X)\le\mathrm{Var}(X)$, com igualdade se e somente se $X$ é gaussiana, porque a gaussiana maximiza a entropia com variância fixa. A potência de entropia é, portanto, uma variância equivalente gaussiana: é a variância da gaussiana que tem a mesma entropia diferencial que $X$.

## Enunciado e esboço da prova da EPI

Para variáveis aleatórias contínuas independentes $X$ e $Y$ com entropias finitas, a desigualdade da potência de entropia afirma que
$$N(X+Y)\ge N(X)+N(Y),$$
com igualdade se e somente se $X$ e $Y$ são gaussianas. Equivalentemente, em termos de entropia,
$$2^{2h(X+Y)}\ge 2^{2h(X)}+2^{2h(Y)}.$$
Dividindo por $2\pi e$ obtém-se a forma aditiva da potência de entropia. A prova pode ser abordada por meio da desigualdade da informação de Fisher e da identidade de de Bruijn: a potência de entropia ao longo do fluxo do calor tem derivada igual à informação de Fisher, e a informação de Fisher de uma soma satisfaz uma desigualdade que leva à EPI. Um caminho mais curto para variáveis gaussianas é a soma direta das variâncias.

## Aplicações a canais com ruído aditivo

Para um canal com ruído aditivo e ruído independente $Z$, a EPI fornece $N(X+Z)\ge N(X)+N(Z)$, o que limita inferiormente a potência de entropia da saída. A cota de variância $N(X+Z)\le\mathrm{Var}(X)+\mathrm{Var}(Z)\le P+N$ limita superiormente a entropia da saída pela de uma gaussiana com variância $P+N$. Para ruído gaussiano $Z$, essas cotas enquadram a entropia da saída e fornecem a recíproca do canal AWGN $I(X;X+Z)\le\tfrac12\log_2(1+P/N)$ para $X$ com potência limitada.

## Teorema

Para variáveis aleatórias contínuas independentes $X$ e $Y$ com entropias diferenciais finitas,
$$N(X+Y)\ge N(X)+N(Y),\qquad\text{equivalentemente}\qquad 2^{2h(X+Y)}\ge 2^{2h(X)}+2^{2h(Y)},$$
com igualdade se e somente se $X$ e $Y$ são gaussianas. Ao longo do fluxo gaussiano $X_t$, a derivada da potência de entropia é $N(X_t)J(X_t)$ pela identidade de de Bruijn, e a desigualdade da informação de Fisher para convolução fornece a desigualdade enunciada. Para variáveis gaussianas, a potência de entropia é igual à variância e a desigualdade se reduz à aditividade das variâncias.

## Exemplo resolvido

Sejam $X$ e $Y$ variáveis gaussianas independentes com variâncias 4 e 9. Suas potências de entropia são $N(X)=4$ e $N(Y)=9$. A soma $X+Y$ é gaussiana com variância $4+9=13$, logo sua potência de entropia é
$$N(X+Y)=13=N(X)+N(Y),$$
que é o caso de igualdade da EPI. Sua entropia diferencial é
$$h(X+Y)=\tfrac12\log_2(2\pi e\cdot13)=3.897315\text{ bits}.$$
Se uma variável tem entropia diferencial $h=1$ bit, sua potência de entropia é
$$N(X)=\frac{1}{2\pi e}2^{2}=\frac{4}{2\pi e}=0.234201,$$
que é menor que a variância de muitas variáveis não gaussianas com a mesma entropia.

## Contraexemplo

A hipótese de independência na EPI não pode ser descartada. Seja $X$ gaussiana com variância $\sigma^2$ e tome $Y=-X$. Então $X+Y=0$ tem potência de entropia zero, enquanto $N(X)+N(Y)=\sigma^2+\sigma^2=2\sigma^2$, logo a desigualdade $0\ge2\sigma^2$ falha. As variáveis são perfeitamente dependentes e se cancelam, o que viola a hipótese de independência. De modo semelhante, uma correlação negativa pode reduzir a variância de uma soma abaixo da soma das variâncias.

### Erro comum

Um erro comum é escrever $N(X+Y)=N(X)+N(Y)$ para todas as variáveis independentes. A igualdade ocorre apenas para parcelas gaussianas; para variáveis independentes não gaussianas a desigualdade é estrita. Outro erro é substituir a variância pela potência de entropia na desigualdade para variáveis não gaussianas, ou descartar a normalização $1/(2\pi e)$ e tratar $2^{2h}$ sozinho como uma variância.

## Conceitos relacionados

Esta aula se baseia na entropia máxima gaussiana e na informação de Fisher e se conecta à capacidade do canal AWGN, à identidade de de Bruijn e a desigualdades extremas na teoria da informação.
