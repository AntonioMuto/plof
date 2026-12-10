# App Android di Plof!

Kotlin, Jetpack Compose, MVVM, Hilt (spec §10.1). Android 8.0+ (API 26).

Il progetto Gradle non è ancora stato creato. Ci sono già le risorse dell'icona:

```
app/src/main/res/
  drawable/ic_launcher_background.xml   sfondo feltro #0D4F4B
  drawable/ic_launcher_foreground.xml   tessera P che cade nella fessura
  drawable/ic_launcher_monochrome.xml   versione a un colore per le icone a tema (Android 13+)
  mipmap-anydpi-v26/ic_launcher.xml     icona adattiva
  mipmap-anydpi-v26/ic_launcher_round.xml
```

Con minSdk 26 bastano le icone adattive vettoriali: non servono PNG per densità.
Nel manifest: `android:icon="@mipmap/ic_launcher"` e `android:roundIcon="@mipmap/ic_launcher_round"`.
L'icona per Google Play (512x512) è `design/logo/plof-icon-store-512.png`.

I file sono generati da `design/tools/build_icons.py`: per cambiarli si modifica lo script.

## Moduli previsti (spec §10.4)

```
app/
core/ui  core/network  core/data  core/dictionary
feature/game  feature/recap  feature/matches  feature/daily
feature/shop  feature/profile  feature/friends  feature/auth
```
