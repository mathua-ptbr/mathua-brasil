# Princípio de Fermat, espelhos e lentes delgadas

Quando a luz se propaga por aberturas muito maiores que seu comprimento de onda, a difração é desprezível e a energia eletromagnética viaja ao longo de raios. O princípio de Fermat unifica a óptica geométrica em uma única lei variacional: um raio de luz entre dois pontos fixos segue um caminho de comprimento óptico estacionário. Desse princípio decorrem a lei da reflexão, a lei de Snell da refração, a reflexão interna total e as equações de formação de imagem paraxial para espelhos esféricos e lentes delgadas usadas em microscópios, câmeras e telescópios.

## Princípio de Fermat e lei de Snell

O comprimento do caminho óptico ao longo de uma curva é $\mathrm{OPL} = \int n(s)\,\mathrm{d}s = c\,t_{\text{travel}}$. Impor $\delta(\mathrm{OPL}) = 0$ através de uma interface plana entre índices $n_1$ e $n_2$ fornece a lei de Snell $n_1\sin\theta_1 = n_2\sin\theta_2$. Quando $n_1 > n_2$, não existe raio refratado real acima do ângulo crítico $\theta_c = \arcsin(n_2/n_1)$, o que produz reflexão interna total.

## Equações paraxiais de lentes delgadas e espelhos

Para raios paraxiais ($\sin\theta \approx \theta$), uma lente esférica delgada de índice $n$ e raios $R_1, R_2$ tem distância focal dada por $1/f = (n - 1)(1/R_1 - 1/R_2)$. Tanto lentes delgadas quanto espelhos esféricos ($f = R/2$) relacionam a distância do objeto $s_o$ à distância da imagem $s_i$ por meio de $1/s_o + 1/s_i = 1/f$.

## Aumento linear transversal e potência óptica

O aumento transversal é $m = h_i/h_o = -s_i/s_o$: $m$ negativo indica imagem real invertida ($s_i > 0$), enquanto $m$ positivo indica imagem virtual direita ($s_i < 0$). Duas lentes delgadas em contato somam suas potências ópticas $P = 1/f$ (dioptrias, $\mathrm{m^{-1}}$): $P_{\text{eff}} = 1/f_1 + 1/f_2$.

## Definição

Com índice adimensional $n = c/v \ge 1$ e ângulos $\theta_1, \theta_2 \in [0, \pi/2]$ medidos a partir da normal à superfície, $\mathrm{OPL} = \int_A^B n\,\mathrm{d}s$ ($\mathrm{m}$, dimensão $L$). Sob a convenção de sinais gaussianos ao longo do eixo óptico ($s_o > 0$ objeto real; $s_i > 0$ imagem real; $f > 0$ lente convergente ou espelho côncavo; $f < 0$ lente divergente ou espelho convexo; todos os comprimentos em $\mathrm{m}$ ou $\mathrm{cm}$):
$$n_1\sin\theta_1 = n_2\sin\theta_2, \qquad \frac{1}{s_o} + \frac{1}{s_i} = \frac{1}{f}, \qquad m = -\frac{s_i}{s_o}.$$

## Dedução

Coloque uma fronteira plana ao longo do eixo $x$ separando $n_1$ (contendo $A = (0, y_1)$) e $n_2$ (contendo $B = (d, -y_2)$) com ponto de cruzamento $(x, 0)$. O comprimento do caminho óptico é
$$\mathrm{OPL}(x) = n_1\sqrt{x^2 + y_1^2} + n_2\sqrt{(d - x)^2 + y_2^2}.$$
Impor $\mathrm{d}(\mathrm{OPL})/\mathrm{d}x = 0$ fornece
$$n_1\frac{x}{\sqrt{x^2 + y_1^2}} - n_2\frac{d - x}{\sqrt{(d - x)^2 + y_2^2}} = 0 \implies n_1\sin\theta_1 = n_2\sin\theta_2.$$
Aplicar $\mathrm{OPL}$ estacionário a uma calota esférica refratora com $\sin\theta \approx \theta$ fornece $1/s_o + 1/s_i = 1/f$.

## Exemplo resolvido

Um objeto está a $s_o = 30\,\mathrm{cm}$ diante de uma lente delgada convergente ($f = 12\,\mathrm{cm}$). Determine $s_i$, $m$ e a potência óptica $P$.

1. Equação da lente delgada: $1/s_i = 1/12 - 1/30 = (5 - 2)/60 = 1/20\,\mathrm{cm^{-1}} \implies s_i = 20\,\mathrm{cm}$ (real). Verificação de unidades: $(\mathrm{cm^{-1}})^{-1} = \mathrm{cm}$.
2. Aumento: $m = -s_i/s_o = -20/30 = -0{,}67$ (invertida e reduzida).
3. Potência: $f = 0{,}12\,\mathrm{m} \implies P = 1/0{,}12 \approx 8{,}33\,\mathrm{D}$.

## Casos limites e validade

No limite da óptica geométrica $\lambda/D \to 0$, os raios permanecem nítidos; quando a abertura $D$ se aproxima de $\lambda$, a difração de Fraunhofer espalha os focos em discos de Airy. Para $s_o \to \infty$, $s_i \to f$. Em ângulos grandes, $\sin\theta \approx \theta$ falha e a aberração esférica desloca os focos marginais para dentro.

### Erro comum

Um erro comum é usar $f$ positivo para lentes divergentes ou espelhos convexos, ou omitir o sinal de menos em $m = -s_i/s_o$. Sempre defina $f < 0$ para sistemas ópticos divergentes e verifique que uma única lente convergente produz imagem virtual direita ($s_i < 0$) apenas quando $0 < s_o < f$.

## Conceitos relacionados

Esta aula se apoia em Reflexão, refração e equações de Fresnel. Ela fornece o limite de raios em contraste com a interferência de ondas em Coerência e interferência de dupla fenda de Young.
