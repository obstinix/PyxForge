; The user's PATH, for the "path" task of pyxforge.iss.
;
; PATH belongs to the user. It is read and written whole, as it is stored: with its %...% names, its
; order, its empty entries and its kind of value, however long it is. Only an entry that this
; installation put at its end is taken out again; one the user made is left alone.

[Code]
const
  PathKey = '{#PathKey}';
  PathValue = 'Path';

  // How the entry went in, so that taking it out gives back exactly what was there.
  PathNew = 'new';     // there was no PATH of the user's own
  PathPlain = 'plain'; // it was empty or ended in a semicolon
  PathAfter = 'after'; // a semicolon was put before the entry

  RegSz = 1;
  RegExpandSz = 2;

var
  OldPathDir, OldPathHow: String; // what the installation before this one added
  NewPathDir, NewPathHow: String; // what this one adds, or keeps

function RegGetValueW(Root: Integer; SubKey, Name: String; Flags: Cardinal; var Kind: Cardinal; Data, Size: Cardinal): Integer;
  external 'RegGetValueW@advapi32.dll stdcall';

// PathKind is the kind of value PATH is: text, or text with %...% names to fill in. 0 when it is neither.
function PathKind: Cardinal;
begin
  // $1000FFFF: any kind, with nothing filled in.
  if (RegGetValueW(HKEY_CURRENT_USER, PathKey, PathValue, $1000FFFF, Result, 0, 0) <> 0) or
     ((Result <> RegSz) and (Result <> RegExpandSz)) then
    Result := 0;
end;

// ReadPath gives the user's PATH; False when it cannot be read as text, and must be left alone.
function ReadPath(var Path: String): Boolean;
begin
  Path := '';
  if not RegValueExists(HKEY_CURRENT_USER, PathKey, PathValue) then
    Result := True
  else
    Result := (PathKind <> 0) and RegQueryStringValue(HKEY_CURRENT_USER, PathKey, PathValue, Path);
end;

procedure WritePath(const Path: String);
var
  Done: Boolean;
begin
  if PathKind = RegSz then
    Done := RegWriteStringValue(HKEY_CURRENT_USER, PathKey, PathValue, Path)
  else
    Done := RegWriteExpandStringValue(HKEY_CURRENT_USER, PathKey, PathValue, Path);
  if not Done then
    Log('PATH was not changed: the registry refused it.');
end;

// FindInPath is where the last entry that is Dir begins, and how long it is; 0 when there is none. Case,
// quotes and a backslash at the end make no difference.
function FindInPath(const Path, Dir: String; var Len: Integer): Integer;
var
  From, Till: Integer;
begin
  Result := 0;
  From := 1;
  while From <= Length(Path) do
  begin
    Till := From;
    while (Till <= Length(Path)) and (Path[Till] <> ';') do
      Till := Till + 1;
    if CompareText(RemoveBackslashUnlessRoot(RemoveQuotes(Trim(Copy(Path, From, Till - From)))), RemoveBackslashUnlessRoot(Dir)) = 0 then
    begin
      Result := From;
      Len := Till - From;
    end;
    From := Till + 1;
  end;
end;

function InPath(const Dir: String): Boolean;
var
  Path: String;
  Len: Integer;
begin
  Result := ReadPath(Path) and (FindInPath(Path, Dir, Len) > 0);
end;

// AddToPath puts Dir at the end, and says how.
function AddToPath(const Dir: String): String;
var
  Path: String;
begin
  Result := '';
  if not ReadPath(Path) then
    Exit;
  if not RegValueExists(HKEY_CURRENT_USER, PathKey, PathValue) then
    Result := PathNew
  else if (Path = '') or (Path[Length(Path)] = ';') then
    Result := PathPlain
  else
    Result := PathAfter;
  if Result = PathAfter then
    Path := Path + ';';
  WritePath(Path + Dir);
end;

// TakeFromPath takes the entry out that AddToPath put in.
procedure TakeFromPath(const Dir, How: String);
var
  Path, Before, After: String;
  At, Len: Integer;
begin
  if not ReadPath(Path) then
    Exit;
  At := FindInPath(Path, Dir, Len);
  if At = 0 then
    Exit;
  Before := Copy(Path, 1, At - 1);
  After := Copy(Path, At + Len, Length(Path));
  // The semicolon that came with it. Another program may have added entries after it since.
  if (How = PathAfter) and (Before <> '') then
    Before := Copy(Before, 1, Length(Before) - 1)
  else if After <> '' then
    After := Copy(After, 2, Length(After));
  if (How = PathNew) and (Before + After = '') then
    RegDeleteValue(HKEY_CURRENT_USER, PathKey, PathValue)
  else
    WritePath(Before + After);
end;

// PlanPath, before anything is copied, finds what is to be done.
procedure PlanPath(const Dir: String; Wanted: Boolean);
begin
  OldPathDir := GetPreviousData('PathDir', '');
  OldPathHow := GetPreviousData('PathHow', '');
  NewPathDir := '';
  NewPathHow := '';
  if not Wanted then
    Exit;
  if (CompareText(OldPathDir, Dir) = 0) and InPath(Dir) then
  begin
    NewPathDir := OldPathDir; // it is there from the last time
    NewPathHow := OldPathHow;
  end
  else if not InPath(Dir) then
    NewPathDir := Dir; // else the user put it there, and it stays theirs
end;

// ChangePath does it, once the files are in place.
procedure ChangePath;
begin
  if (OldPathDir <> '') and (CompareText(OldPathDir, NewPathDir) <> 0) then
    TakeFromPath(OldPathDir, OldPathHow);
  if (NewPathDir <> '') and not InPath(NewPathDir) then
    NewPathHow := AddToPath(NewPathDir);
end;

// Setup asks for what the next installation and the uninstaller should know when the files are in place,
// and before it is finished.
procedure RegisterPreviousData(PreviousDataKey: Integer);
begin
  ChangePath;
  SetPreviousData(PreviousDataKey, 'PathDir', NewPathDir);
  SetPreviousData(PreviousDataKey, 'PathHow', NewPathHow);
end;

// ForgetPath is the uninstaller's part.
procedure ForgetPath;
begin
  if GetPreviousData('PathDir', '') <> '' then
    TakeFromPath(GetPreviousData('PathDir', ''), GetPreviousData('PathHow', ''));
end;
