# Estados coerentes do oscilador harmônico

Os autoestados estacionários de Fock $|n\rangle$ de um oscilador harmônico têm energia fixa e deslocamento médio permanentemente nulo $\langle x\rangle = 0$, não se parecendo em nada com um pêndulo clássico em oscilação. Erwin Schrödinger e Roy Glauber construíram os estados quânticos mais próximos do clássico de um oscilador ou modo de laser: os estados coerentes $|\alpha\rangle$, definidos como autoestados do operador de aniquilação $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ para qualquer número complexo $\alpha$. Um estado coerente preserva a incerteza mínima $\sigma_x\sigma_p = \hbar/2$ para sempre, sem se espalhar, enquanto seu centro executa um movimento senoidal clássico exato.

## Autoestados de aniquilação e estatística de Fock de Poisson

Resolvendo $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ na base de Fock, obtém-se $|\alpha\rangle = e^{-|\alpha|^2/2}\sum_{n=0}^\infty (\alpha^n/\sqrt{n!})|n\rangle$. As contagens de fótons ou fônons seguem uma distribuição de Poisson $P(n) = e^{-\bar{n}}\bar{n}^n/n!$ com média $\bar{n} = |\alpha|^2$ e desvio padrão $\Delta N = |\alpha|$.

## Incerteza mínima e evolução temporal sem espalhamento

Sob $\hat{H} = \hbar\omega(\hat{N} + \frac{1}{2})$, cada componente de Fock ganha $e^{-i(n+1/2)\omega t}$, rotacionando o autovalor para $|\alpha(t)\rangle = e^{-i\omega t/2}|\alpha e^{-i\omega t}\rangle$. Os centros oscilam classicamente como $\langle x\rangle(t) = \sqrt{2}\,x_0|\alpha|\cos(\omega t - \phi)$, enquanto $\sigma_x = x_0/\sqrt{2}$ e $\sigma_p = p_0/\sqrt{2}$ permanecem congelados.

## Supercompletude e sobreposição de estados coerentes

Como $\hat{a}$ não é hermitiano, estados coerentes distintos NÃO são ortogonais: $|\langle\beta|\alpha\rangle|^2 = \exp(-|\alpha - \beta|^2)$. Dois estados coerentes se aproximam da ortogonalidade apenas quando a separação no espaço de fase satisfaz $|\alpha - \beta| \gg 1$.

## Definição

Para $\alpha \in \mathbb{C}$ complexo, o estado coerente normalizado $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ satisfaz
$$|\alpha\rangle = e^{-|\alpha|^2/2}\sum_{n=0}^\infty \frac{\alpha^n}{\sqrt{n!}}|n\rangle, \qquad P(n) = e^{-|\alpha|^2}\frac{|\alpha|^{2n}}{n!}, \qquad |\langle\beta|\alpha\rangle|^2 = e^{-|\alpha - \beta|^2},$$
com $\langle\hat{N}\rangle = |\alpha|^2$, $\Delta N = |\alpha|$, $\langle\hat{H}\rangle = \hbar\omega(|\alpha|^2 + \frac{1}{2})$ e $\Delta H = \hbar\omega|\alpha|$.

## Dedução

Substituindo $|\alpha\rangle = \sum c_n|n\rangle$ em $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$, obtém-se $c_{n+1}\sqrt{n+1} = \alpha c_n \implies c_n = (\alpha^n/\sqrt{n!})c_0$; a normalização $|c_0|^2 e^{|\alpha|^2} = 1$ fixa $c_0 = e^{-|\alpha|^2/2}$. Ordenando normalmente $\hat{N}^2 = (\hat{a}^\dagger)^2\hat{a}^2 + \hat{a}^\dagger\hat{a}$, obtém-se $\langle\hat{N}^2\rangle = |\alpha|^4 + |\alpha|^2 \implies \Delta N = |\alpha|$. Somando $\langle\beta|\alpha\rangle = e^{-(|\alpha|^2+|\beta|^2)/2}e^{\beta^*\alpha}$, chega-se a $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha - \beta|^2}$.

## Exemplo resolvido

Um modo de cavidade óptica ($\hbar\omega = 2.0\,\mathrm{eV}$) está no estado coerente $|\alpha = 3.0\rangle$. Encontre $\bar{n}$, $\Delta N$, $\langle H\rangle$, $\Delta H$ e $|\langle 2.0|3.0\rangle|^2$.

1. Estatística do número: $\bar{n} = |\alpha|^2 = 9.0$ e $\Delta N = |\alpha| = 3.0$.
2. Estatística da energia: $\langle H\rangle = 2.0(9.0 + 0.5) = 19.0\,\mathrm{eV}$ e $\Delta H = 2.0(3.0) = 6.0\,\mathrm{eV}$. Verificação de unidade: $\mathrm{eV}$.
3. Sobreposição: $|\langle 2.0|3.0\rangle|^2 = e^{-|3.0 - 2.0|^2} = e^{-1} \approx 0.3679$.

## Casos limites e validade

Quando $|\alpha| \to 0$, $|\alpha\rangle \to |0\rangle$ recupera o estado fundamental de vácuo. Quando $|\alpha| \to \infty$ (laser clássico), a flutuação relativa $\Delta N/\bar{n} = 1/|\alpha| \to 0$ se anula. A evolução sem espalhamento exige $\hat{H}$ estritamente harmônico; não linearidades de Kerr distorcem os estados coerentes em estados comprimidos não clássicos.

### Erro comum

Os estudantes frequentemente supõem que estados coerentes distintos são ortogonais ou confundem $|\alpha = 2\rangle$ com o estado de Fock $|n = 2\rangle$. Os estados coerentes sempre se sobrepõem com $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha-\beta|^2} > 0$, e $|\alpha = 2\rangle$ tem média $\bar{n} = 4$ distribuída por todos os $n \ge 0$.

## Conceitos relacionados

Esta aula se baseia nos operadores escada de criação e aniquilação e fundamenta os limites de ruído de disparo na interferometria a laser.
